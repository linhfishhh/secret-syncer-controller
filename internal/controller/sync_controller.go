package controller

import (
	"context"
	"fmt"

	"github.com/linhfishhh/secret-syncer-controller/internal/config"
	"github.com/linhfishhh/secret-syncer-controller/internal/utils"
	"github.com/linhfishhh/secret-syncer-controller/internal/vault"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

type SecretReconciler struct {
	client.Client
	Scheme      *runtime.Scheme
	VaultClient *vault.Client
	Config      *config.Config
}

func NewSecretReconciler(mgr ctrl.Manager, vaultClient *vault.Client, cfg *config.Config) *SecretReconciler {
	return &SecretReconciler{
		Client:      mgr.GetClient(),
		Scheme:      mgr.GetScheme(),
		VaultClient: vaultClient,
		Config:      cfg,
	}
}

func (r *SecretReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Reconciling secret", "secret", req.NamespacedName)

	// Fetch the Secret
	var secret corev1.Secret
	if err := r.Get(ctx, req.NamespacedName, &secret); err != nil {
		logger.Error(err, "Unable to fetch Secret")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Check if this secret should be synced with Vault
	if !utils.ShouldSyncSecret(&secret) {
		return ctrl.Result{}, nil
	}

	// Get Vault path from annotation
	vaultPath, exists := utils.GetVaultPath(&secret)
	if !exists {
		logger.Info("Secret missing vault path annotation")
		return ctrl.Result{}, nil
	}

	// Sync secret from Vault
	if err := r.syncSecretFromVault(ctx, &secret, vaultPath); err != nil {
		logger.Error(err, "Failed to sync secret from Vault")
		utils.UpdateSyncAnnotations(&secret, false, 0, err)
		if updateErr := r.Update(ctx, &secret); updateErr != nil {
			logger.Error(updateErr, "Failed to update secret annotations")
		}
		return ctrl.Result{RequeueAfter: r.Config.Controller.SyncInterval}, err
	}

	logger.Info("Successfully synced secret from Vault")
	return ctrl.Result{RequeueAfter: r.Config.Controller.SyncInterval}, nil
}

func (r *SecretReconciler) syncSecretFromVault(ctx context.Context, secret *corev1.Secret, vaultPath string) error {
	logger := log.FromContext(ctx)

	// Read secret from Vault
	vaultRole, _ := utils.GetRoleByAnnotation(secret)
	secretData, err := r.VaultClient.ReadSecret(vaultPath, vaultRole)

	if err != nil {
		return fmt.Errorf("failed to read secret from Vault: %w", err)
	}

	if len(secretData.Data) == 0 {
		logger.Info("No data found in Vault secret", "path", vaultPath)
		return nil
	}

	// Update the Kubernetes secret
	secret.Data = secretData.Data
	utils.UpdateSyncAnnotations(secret, true, len(secretData.Data), nil)

	if err := r.Update(ctx, secret); err != nil {
		return fmt.Errorf("failed to update Kubernetes secret: %w", err)
	}

	logger.Info("Successfully updated secret with Vault data",
		"path", vaultPath, "keys", len(secretData.Data))
	return nil
}

func (r *SecretReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Secret{}).
		WithOptions(controller.Options{
			MaxConcurrentReconciles: r.Config.Controller.MaxConcurrentReconciles,
		}).
		Complete(r)
}
