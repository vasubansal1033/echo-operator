// Package controllers contains the main controller logic for the echo-operator
package controllers

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	echoserverv1alpha1 "echo-operator/api/v1alpha1"
)

// EchoServerReconciler is the main controller that manages EchoServer resources
// It implements the reconciliation logic to ensure the desired state matches the actual state
type EchoServerReconciler struct {
	client.Client                 // Kubernetes client for API operations
	Scheme        *runtime.Scheme // Scheme for type registration and conversion
}

// Reconcile is the main reconciliation loop
// This is where the "magic" happens - bringing actual state to desired state
// It gets called whenever an EchoServer resource is created, updated, or deleted
func (r *EchoServerReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	log.Info("Reconciling EchoServer", "namespace", req.Namespace, "name", req.Name)

	// Step 1: Fetch the EchoServer instance from the cluster
	echoServer := &echoserverv1alpha1.EchoServer{}
	err := r.Get(ctx, req.NamespacedName, echoServer)
	if err != nil {
		if errors.IsNotFound(err) {
			// Resource was deleted, cleanup is handled by owner references
			log.Info("EchoServer resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get EchoServer")
		return ctrl.Result{}, err
	}

	// Step 2: Reconcile Deployment - ensure the echo server pods are running
	deployment := r.buildDeployment(echoServer)
	if err := r.reconcileDeployment(ctx, echoServer, deployment); err != nil {
		log.Error(err, "Failed to reconcile Deployment")
		return ctrl.Result{}, err
	}

	// Step 3: Reconcile Service - ensure the echo server is accessible
	service := r.buildService(echoServer)
	if err := r.reconcileService(ctx, echoServer, service); err != nil {
		log.Error(err, "Failed to reconcile Service")
		return ctrl.Result{}, err
	}

	// Step 4: Update Status - reflect the current state in the EchoServer status
	if err := r.updateStatus(ctx, echoServer); err != nil {
		log.Error(err, "Failed to update EchoServer status")
		return ctrl.Result{}, err
	}

	log.Info("Successfully reconciled EchoServer")
	// Requeue after 30 seconds to periodically check status
	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

// reconcileDeployment ensures the Deployment exists and matches desired state
// This function implements the create-or-update pattern for the Deployment resource
func (r *EchoServerReconciler) reconcileDeployment(ctx context.Context, echo *echoserverv1alpha1.EchoServer, desired *appsv1.Deployment) error {
	log := log.FromContext(ctx)

	// Check if the Deployment already exists
	found := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, found)

	if err != nil && errors.IsNotFound(err) {
		// Deployment doesn't exist, create it
		log.Info("Creating new Deployment", "namespace", desired.Namespace, "name", desired.Name)
		// Set owner reference so the Deployment gets deleted when EchoServer is deleted
		if err := ctrl.SetControllerReference(echo, desired, r.Scheme); err != nil {
			return err
		}
		return r.Create(ctx, desired)
	} else if err != nil {
		// Some other error occurred
		return err
	}

	// Deployment exists, check if it needs updating
	// For simplicity, we only check replica count changes
	if *found.Spec.Replicas != *desired.Spec.Replicas {
		log.Info("Updating Deployment replicas", "from", *found.Spec.Replicas, "to", *desired.Spec.Replicas)
		found.Spec.Replicas = desired.Spec.Replicas
		found.Spec.Template = desired.Spec.Template
		return r.Update(ctx, found)
	}

	return nil
}

// reconcileService ensures the Service exists and is properly configured
// This function implements the create-or-update pattern for the Service resource
func (r *EchoServerReconciler) reconcileService(ctx context.Context, echo *echoserverv1alpha1.EchoServer, desired *corev1.Service) error {
	log := log.FromContext(ctx)

	// Check if the Service already exists
	found := &corev1.Service{}
	err := r.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, found)

	if err != nil && errors.IsNotFound(err) {
		// Service doesn't exist, create it
		log.Info("Creating new Service", "namespace", desired.Namespace, "name", desired.Name)
		// Set owner reference so the Service gets deleted when EchoServer is deleted
		if err := ctrl.SetControllerReference(echo, desired, r.Scheme); err != nil {
			return err
		}
		return r.Create(ctx, desired)
	}

	// Return any other error (Service exists or other issues)
	return err
}

// buildDeployment constructs the desired Deployment based on EchoServer spec
// This creates a Deployment that will run the echo server pods with the specified configuration
func (r *EchoServerReconciler) buildDeployment(echo *echoserverv1alpha1.EchoServer) *appsv1.Deployment {
	// Create labels for the Deployment and its pods
	labels := map[string]string{
		"app":        "echoserver", // Identifies this as an echo server
		"controller": echo.Name,    // Links to the specific EchoServer instance
	}

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      echo.Name + "-deployment", // Unique name for this deployment
			Namespace: echo.Namespace,            // Same namespace as the EchoServer
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &echo.Spec.Replicas, // Number of pods to run
			Selector: &metav1.LabelSelector{
				MatchLabels: labels, // Selects pods with these labels
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels, // Labels applied to the pods
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "echoserver",
							Image: "ealen/echo-server:latest", // Public echo server image
							Ports: []corev1.ContainerPort{
								{
									ContainerPort: echo.Spec.Port, // Port the container listens on
									Protocol:      corev1.ProtocolTCP,
								},
							},
							Env: []corev1.EnvVar{
								{
									Name:  "PORT",
									Value: fmt.Sprintf("%d", echo.Spec.Port), // Tell the container which port to use
								},
								{
									Name:  "ECHO_MESSAGE",
									Value: echo.Spec.Message, // Custom message to echo back
								},
							},
						},
					},
				},
			},
		},
	}
}

// buildService constructs the desired Service to expose the echo server
// This creates a NodePort service for easy access in Minikube
func (r *EchoServerReconciler) buildService(echo *echoserverv1alpha1.EchoServer) *corev1.Service {
	// Use the same labels as the Deployment for service discovery
	labels := map[string]string{
		"app":        "echoserver", // Identifies this as an echo server
		"controller": echo.Name,    // Links to the specific EchoServer instance
	}

	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      echo.Name + "-service", // Unique name for this service
			Namespace: echo.Namespace,         // Same namespace as the EchoServer
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Selector: labels, // Selects pods with these labels (the echo server pods)
			Ports: []corev1.ServicePort{
				{
					Port:       80,                                  // Port the service exposes
					TargetPort: intstr.FromInt(int(echo.Spec.Port)), // Port on the pods to forward to
					Protocol:   corev1.ProtocolTCP,
				},
			},
			Type: corev1.ServiceTypeNodePort, // NodePort for easy access in Minikube
		},
	}
}

// updateStatus updates the EchoServer status with current state
// This reflects the actual state of the Deployment in the EchoServer status
func (r *EchoServerReconciler) updateStatus(ctx context.Context, echo *echoserverv1alpha1.EchoServer) error {
	// Get the deployment to check actual replica status
	deployment := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{
		Name:      echo.Name + "-deployment",
		Namespace: echo.Namespace,
	}, deployment)

	if err != nil {
		return err
	}

	// Update the available replicas count
	echo.Status.AvailableReplicas = deployment.Status.AvailableReplicas

	// Create a Ready condition based on deployment status
	condition := metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionTrue,
		LastTransitionTime: metav1.Now(),
		Reason:             "DeploymentReady",
		Message:            fmt.Sprintf("%d/%d replicas available", deployment.Status.AvailableReplicas, echo.Spec.Replicas),
	}

	// If not all replicas are available, mark as not ready
	if deployment.Status.AvailableReplicas < echo.Spec.Replicas {
		condition.Status = metav1.ConditionFalse
		condition.Reason = "DeploymentNotReady"
	}

	// Update the conditions
	echo.Status.Conditions = []metav1.Condition{condition}

	// Update the status in the cluster
	return r.Status().Update(ctx, echo)
}

// SetupWithManager sets up the controller with the Manager
// This configures what resources the controller should watch and manage
func (r *EchoServerReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&echoserverv1alpha1.EchoServer{}). // Watch for EchoServer resources (primary resource)
		Owns(&appsv1.Deployment{}).            // Watch for Deployment changes (owned by EchoServer)
		Owns(&corev1.Service{}).               // Watch for Service changes (owned by EchoServer)
		Complete(r)
}
