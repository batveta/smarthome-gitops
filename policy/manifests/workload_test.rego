package main

import rego.v1

labels := {"org.bstu.course": "RSIOT", "org.bstu.variant": "27", "org.bstu.slug": "230225-v27"}

good_image := "ghcr.io/batveta/alerts:0123456789abcdef0123456789abcdef01234567"

deployment := {
	"kind": "Deployment",
	"metadata": {"name": "alerts", "namespace": "gitops27", "labels": labels},
	"spec": {
		"replicas": 2,
		"template": {
			"metadata": {"labels": labels},
			"spec": {
				"securityContext": {"runAsNonRoot": true},
				"containers": [{
					"name": "alerts",
					"image": good_image,
					"resources": {"requests": {"cpu": "50m", "memory": "32Mi"}, "limits": {"cpu": "200m", "memory": "64Mi"}},
					"readinessProbe": {}, "livenessProbe": {},
					"securityContext": {"allowPrivilegeEscalation": false},
				}],
			},
		},
	},
}

test_correct_deployment_passes if {
	count(deny) == 0 with input as deployment
}

test_latest_tag_denied if {
	bad := json.patch(deployment, [{"op": "replace", "path": "/spec/template/spec/containers/0/image", "value": "ghcr.io/batveta/alerts:latest"}])
	count(deny) == 1 with input as bad
}

test_foreign_registry_denied if {
	bad := json.patch(deployment, [{"op": "replace", "path": "/spec/template/spec/containers/0/image", "value": "docker.io/library/nginx:0123456789abcdef0123456789abcdef01234567"}])
	count(deny) == 1 with input as bad
}

test_missing_limits_denied if {
	bad := json.patch(deployment, [{"op": "remove", "path": "/spec/template/spec/containers/0/resources/limits"}])
	count(deny) == 2 with input as bad
}

test_single_replica_denied if {
	bad := json.patch(deployment, [{"op": "replace", "path": "/spec/replicas", "value": 1}])
	count(deny) == 1 with input as bad
}

test_root_user_denied if {
	bad := json.patch(deployment, [{"op": "remove", "path": "/spec/template/spec/securityContext/runAsNonRoot"}])
	count(deny) == 1 with input as bad
}

test_missing_probe_denied if {
	bad := json.patch(deployment, [{"op": "remove", "path": "/spec/template/spec/containers/0/readinessProbe"}])
	count(deny) == 1 with input as bad
}

test_missing_slug_denied if {
	bad := json.patch(deployment, [{"op": "remove", "path": "/metadata/labels/org.bstu.slug"}])
	count(deny) == 1 with input as bad
}

test_foreign_namespace_denied if {
	bad := json.patch(deployment, [{"op": "replace", "path": "/metadata/namespace", "value": "default"}])
	count(deny) == 1 with input as bad
}
