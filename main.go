// Package main implements a Kubernetes operator for managing EchoServer custom resources.
// This operator watches for EchoServer resources and creates/manages corresponding
// Deployments and Services to run echo servers in the cluster.
package main

import (
	"flag"
	"os"

	// Kubernetes API imports
	// For Deployment resources
	// For Service and Pod resources
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"

	// Controller runtime imports
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	// Local imports
	echoserverv1alpha1 "echo-operator/api/v1alpha1"
	"echo-operator/controllers"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(echoserverv1alpha1.AddToScheme(scheme))
}

func main() {
	// Set up logging
	opts := zap.Options{
		Development: true,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	// Get kubeconfig - this will automatically use the current context (minikube)
	// Make sure your kubectl context is set to minikube: kubectl config use-context minikube
	config, err := ctrl.GetConfig()
	if err != nil {
		setupLog.Error(err, "Failed to get kubeconfig")
		os.Exit(1)
	}

	// Initialize the controller manager with a new scheme
	mgr, err := ctrl.NewManager(config, ctrl.Options{
		Scheme: scheme,
	})
	if err != nil {
		setupLog.Error(err, "Unable to start manager")
		os.Exit(1)
	}

	// Create and register the EchoServer reconciler with the manager
	if err = (&controllers.EchoServerReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Unable to create controller", "controller", "EchoServer")
		os.Exit(1)
	}

	// Health checks are optional for this simple operator

	setupLog.Info("Starting manager")
	// Start the manager - this will start all registered controllers
	// The manager will handle graceful shutdown on SIGTERM/SIGINT
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "Problem running manager")
		os.Exit(1)
	}
}
