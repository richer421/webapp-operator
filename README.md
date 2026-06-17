# webapp-operator

A small, self-contained Kubernetes operator written with
[controller-runtime](https://github.com/kubernetes-sigs/controller-runtime).
It manages a custom resource, `WebApp`, and reconciles it into a backing
`Deployment`.

```
apps.example.com/v1alpha1, Kind=WebApp
  spec:   { image, replicas, port }
  status: { availableReplicas, observedGeneration, conditions[] }
```

## Layout

```
api/v1alpha1/        WebApp API types, scheme registration, deepcopy
internal/controller/ WebAppReconciler + unit tests (fake client, no cluster)
cmd/                 manager entrypoint
config/              CRD manifest and a sample WebApp
```

## Current behaviour (baseline)

The `WebAppReconciler` implements only the **create-if-missing** happy path:
when a `WebApp` exists and no Deployment of the same name exists yet, it creates
one with an owner reference back to the `WebApp`. If the Deployment already
exists, it does nothing.

The controller does **not** yet:

- reconcile drift — i.e. update the Deployment when the `WebApp` spec changes
  (`image`, `replicas`, `port`);
- report status — `availableReplicas`, the `Ready` condition, or
  `observedGeneration`.

## Develop

```sh
go build ./...
go test ./...
```

Tests run against the controller-runtime fake client, so no Kubernetes cluster
or `envtest` binaries are required.
