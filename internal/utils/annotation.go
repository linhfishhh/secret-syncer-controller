package utils

import (
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
)

const (
	VaultSecretRoleAnnotation = "vault.io/vault-role"
	VaultSecretPathAnnotation = "vault.io/secret-path"
	VaultSyncAnnotation       = "vault.io/sync"
	VaultLastSyncAnnotation   = "vault.io/last-sync"
	VaultSyncStatusAnnotation = "vault.io/sync-status"
)

func ShouldSyncSecret(secret *corev1.Secret) bool {
	if secret.Annotations == nil {
		return false
	}

	syncValue, exists := secret.Annotations[VaultSyncAnnotation]
	return exists && syncValue == "true"
}

// GetVaultPath extracts the Vault path from secret annotations
func GetVaultPath(secret *corev1.Secret) (string, bool) {
	if secret.Annotations == nil {
		return "", false
	}

	path, exists := secret.Annotations[VaultSecretPathAnnotation]
	return path, exists
}

func UpdateSyncAnnotations(secret *corev1.Secret, success bool, keyCount int, err error) {
	if secret.Annotations == nil {
		secret.Annotations = make(map[string]string)
	}

	secret.Annotations[VaultLastSyncAnnotation] = time.Now().Format(time.RFC3339)
	secret.Annotations["vault.io/key-count"] = fmt.Sprintf("%d", keyCount)

	if success {
		secret.Annotations[VaultSyncStatusAnnotation] = "success"
		delete(secret.Annotations, "vault.io/sync-error")
	} else {
		secret.Annotations[VaultSyncStatusAnnotation] = "failed"
		if err != nil {
			secret.Annotations["vault.io/sync-error"] = err.Error()
		}
	}
}

func GetRoleByAnnotation(secret *corev1.Secret) (string, bool) {
	if secret.Annotations == nil {
		return "", false
	}

	role, exists := secret.Annotations[VaultSecretRoleAnnotation]
	return role, exists
}
