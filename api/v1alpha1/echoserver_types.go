// Package v1alpha1 contains API Schema definitions for the echo-operator v1alpha1 API group
// +kubebuilder:object:generate=true
// +groupName=example.com
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EchoServerSpec defines the desired state of EchoServer
// This is what the user specifies when creating an EchoServer resource
type EchoServerSpec struct {
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	// +kubebuilder:default=1
	Replicas int32 `json:"replicas"` // Number of echo server pods to run

	// +kubebuilder:default="Hello from EchoServer!"
	Message string `json:"message,omitempty"` // Custom message that the echo server will return

	// +kubebuilder:validation:Minimum=1024
	// +kubebuilder:validation:Maximum=65535
	// +kubebuilder:default=8080
	Port int32 `json:"port,omitempty"` // Port number for the echo server to listen on
}

// EchoServerStatus defines the observed state of EchoServer
// This is updated by the operator to reflect the current state
type EchoServerStatus struct {
	// AvailableReplicas is the number of ready pods
	AvailableReplicas int32 `json:"availableReplicas,omitempty"`

	// Conditions represent the latest available observations of the EchoServer's state
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// EchoServer is the main custom resource type for our operator
// It represents an echo server deployment with its desired configuration
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=echo
type EchoServer struct {
	metav1.TypeMeta   `json:",inline"`            // API version and kind information
	metav1.ObjectMeta `json:"metadata,omitempty"` // Name, namespace, labels, etc.
	Spec              EchoServerSpec              `json:"spec,omitempty"`   // Desired state
	Status            EchoServerStatus            `json:"status,omitempty"` // Observed state
}

// EchoServerList contains a list of EchoServer resources
// This is used by the Kubernetes API for listing operations
// +kubebuilder:object:root=true
type EchoServerList struct {
	metav1.TypeMeta `json:",inline"`            // API version and kind information
	metav1.ListMeta `json:"metadata,omitempty"` // List metadata (continue token, etc.)
	Items           []EchoServer                `json:"items"` // The actual list of EchoServer resources
}

// DeepCopyObject returns a generically typed copy of an object
// Required by the runtime.Object interface for Kubernetes client operations
func (in *EchoServer) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopy returns a deep copy of the EchoServer
// Creates a completely independent copy of the EchoServer object
func (in *EchoServer) DeepCopy() *EchoServer {
	if in == nil {
		return nil
	}
	out := new(EchoServer)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies all properties of this object into another object of the same type
// Performs a deep copy of all fields, including nested objects
func (in *EchoServer) DeepCopyInto(out *EchoServer) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopyObject returns a generically typed copy of an object
// Required by the runtime.Object interface for Kubernetes client operations
func (in *EchoServerList) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopy returns a deep copy of the EchoServerList
// Creates a completely independent copy of the EchoServerList object
func (in *EchoServerList) DeepCopy() *EchoServerList {
	if in == nil {
		return nil
	}
	out := new(EchoServerList)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies all properties of this object into another object of the same type
// Performs a deep copy of all fields, including the Items slice
func (in *EchoServerList) DeepCopyInto(out *EchoServerList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		in, out := &in.Items, &out.Items
		*out = make([]EchoServer, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
}

// DeepCopyInto copies all properties of this object into another object of the same type
// Simple copy since EchoServerSpec only contains primitive types
func (in *EchoServerSpec) DeepCopyInto(out *EchoServerSpec) {
	*out = *in
}

// DeepCopyInto copies all properties of this object into another object of the same type
// Handles the Conditions slice which contains complex objects
func (in *EchoServerStatus) DeepCopyInto(out *EchoServerStatus) {
	*out = *in
	if in.Conditions != nil {
		in, out := &in.Conditions, &out.Conditions
		*out = make([]metav1.Condition, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
}
