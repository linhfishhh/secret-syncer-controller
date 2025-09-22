package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/linhfishhh/secret-syncer-controller/internal/config"
	"github.com/linhfishhh/secret-syncer-controller/internal/controller"
	"github.com/linhfishhh/secret-syncer-controller/internal/vault"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// Ignore error if .env file doesn't exist
	}

	devMode := os.Getenv("DEV_MODE") == "true"
	ctrl.SetLogger(zap.New(zap.UseDevMode(devMode)))
	setupLog := ctrl.Log.WithName("setup")

	cfg, err := config.LoadConfig()

	if err != nil {
		setupLog.Error(err, "Failed to load configuration")
		os.Exit(1)
	}

	vaultClient, err := vault.NewClient(&cfg.Vault)
	if err != nil {
		setupLog.Error(err, "Failed to initialize Vault client")
		os.Exit(1)
	}

	if err := vaultClient.TestConnection(); err != nil {
		setupLog.Error(err, "Failed to connect to Vault")
		os.Exit(1)
	}
	setupLog.Info("Successfully connected to Vault", "address", cfg.Vault.Address)

	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		setupLog.Error(err, "Failed to add core/v1 to scheme")
		os.Exit(1)
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                  scheme,
		LeaderElection:          cfg.Controller.EnableLeaderElection,
		LeaderElectionID:        "vault-secret-sync-controller",
		LeaderElectionNamespace: "default",
		Metrics: server.Options{
			BindAddress: cfg.Controller.MetricAddr,
		},
		HealthProbeBindAddress: ":8081",
	})

	if err != nil {
		setupLog.Error(err, "Failed to create manager")
		os.Exit(1)
	}

	// Setup the SecretReconciler
	secretReconciler := controller.NewSecretReconciler(mgr, vaultClient, cfg)
	if err := secretReconciler.SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Failed to setup SecretReconciler")
		os.Exit(1)
	}

	setupLog.Info("Starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "Problem running manager")
		os.Exit(1)
	}
}
