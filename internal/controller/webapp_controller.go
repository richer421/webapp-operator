package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	appsv1alpha1 "github.com/richer421/webapp-operator/api/v1alpha1"
)

// WebAppReconciler reconciles a WebApp object into a backing Deployment.
type WebAppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.example.com,resources=webapps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.example.com,resources=webapps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete

// Reconcile drives the observed state of a WebApp toward its desired state.
//
// Baseline behaviour: this controller only implements the create-if-missing
// happy path. It creates the backing Deployment when one does not yet exist and
// otherwise does nothing.
//
// It does NOT yet:
//   - reconcile drift (update the Deployment when the WebApp spec changes),
//   - report status (AvailableReplicas / Conditions / ObservedGeneration).
//
// Implementing those behaviours is the feature task; see README.md.
func (r *WebAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var webapp appsv1alpha1.WebApp
	if err := r.Get(ctx, req.NamespacedName, &webapp); err != nil {
		// The WebApp was deleted; nothing to reconcile. Owned Deployments are
		// garbage-collected via owner references.
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	var existing appsv1.Deployment
	err := r.Get(ctx, types.NamespacedName{Name: webapp.Name, Namespace: webapp.Namespace}, &existing)
	if err == nil {
		// A Deployment already exists. The baseline does not reconcile drift.
		return ctrl.Result{}, nil
	}
	if !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}

	dep := r.deploymentFor(&webapp)
	if err := controllerutil.SetControllerReference(&webapp, dep, r.Scheme); err != nil {
		return ctrl.Result{}, err
	}
	if err := r.Create(ctx, dep); err != nil {
		return ctrl.Result{}, err
	}
	logger.Info("created Deployment for WebApp", "deployment", dep.Name)
	return ctrl.Result{}, nil
}

// deploymentFor builds the desired Deployment for the given WebApp.
func (r *WebAppReconciler) deploymentFor(app *appsv1alpha1.WebApp) *appsv1.Deployment {
	replicas := app.Spec.Replicas
	labels := map[string]string{"app": app.Name}

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  "webapp",
						Image: app.Spec.Image,
						Ports: []corev1.ContainerPort{{ContainerPort: app.Spec.Port}},
					}},
				},
			},
		},
	}
}

// SetupWithManager registers the reconciler with the manager.
func (r *WebAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.WebApp{}).
		Owns(&appsv1.Deployment{}).
		Complete(r)
}
