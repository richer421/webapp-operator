package controller

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	appsv1alpha1 "github.com/richer421/webapp-operator/api/v1alpha1"
)

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(s); err != nil {
		t.Fatalf("add client-go scheme: %v", err)
	}
	if err := appsv1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("add webapp scheme: %v", err)
	}
	return s
}

func newWebApp() *appsv1alpha1.WebApp {
	return &appsv1alpha1.WebApp{
		ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default"},
		Spec: appsv1alpha1.WebAppSpec{
			Image:    "nginx:1.25",
			Replicas: 2,
			Port:     80,
		},
	}
}

// newClient builds a fake client with the WebApp status subresource enabled, so
// the same harness works whether or not the controller reports status.
func newClient(s *runtime.Scheme, objs ...client.Object) client.Client {
	return fake.NewClientBuilder().
		WithScheme(s).
		WithStatusSubresource(&appsv1alpha1.WebApp{}).
		WithObjects(objs...).
		Build()
}

func reconcileOnce(t *testing.T, c client.Client, s *runtime.Scheme) {
	t.Helper()
	r := &WebAppReconciler{Client: c, Scheme: s}
	if _, err := r.Reconcile(context.Background(), ctrl.Request{
		NamespacedName: types.NamespacedName{Name: "demo", Namespace: "default"},
	}); err != nil {
		t.Fatalf("reconcile returned error: %v", err)
	}
}

// TestReconcileCreatesDeployment verifies the create-if-missing happy path.
func TestReconcileCreatesDeployment(t *testing.T) {
	s := newScheme(t)
	c := newClient(s, newWebApp())

	reconcileOnce(t, c, s)

	var dep appsv1.Deployment
	key := types.NamespacedName{Name: "demo", Namespace: "default"}
	if err := c.Get(context.Background(), key, &dep); err != nil {
		t.Fatalf("expected Deployment to be created: %v", err)
	}
	if dep.Spec.Replicas == nil || *dep.Spec.Replicas != 2 {
		t.Errorf("replicas = %v, want 2", dep.Spec.Replicas)
	}
	if got := dep.Spec.Template.Spec.Containers[0].Image; got != "nginx:1.25" {
		t.Errorf("image = %q, want nginx:1.25", got)
	}
	if len(dep.OwnerReferences) != 1 || dep.OwnerReferences[0].Name != "demo" {
		t.Errorf("expected one owner reference to WebApp demo, got %+v", dep.OwnerReferences)
	}
}

// TestReconcileCreateIsIdempotent verifies repeated reconciles do not duplicate
// the Deployment.
func TestReconcileCreateIsIdempotent(t *testing.T) {
	s := newScheme(t)
	c := newClient(s, newWebApp())

	reconcileOnce(t, c, s)
	reconcileOnce(t, c, s)

	var list appsv1.DeploymentList
	if err := c.List(context.Background(), &list); err != nil {
		t.Fatalf("list deployments: %v", err)
	}
	if len(list.Items) != 1 {
		t.Errorf("expected exactly 1 Deployment, got %d", len(list.Items))
	}
}

// TestReconcileMissingWebAppIsNoop verifies a deleted WebApp does not error.
func TestReconcileMissingWebAppIsNoop(t *testing.T) {
	s := newScheme(t)
	c := newClient(s)
	reconcileOnce(t, c, s)
}
