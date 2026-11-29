# Правила для манифестов, которые Argo CD переносит в кластер.
package main

import rego.v1

workload_kinds := {"Deployment", "Rollout"}

required_labels := ["org.bstu.course", "org.bstu.variant", "org.bstu.slug"]

allowed_namespaces := {"gitops27", "gitops27-prod"}

is_workload if input.kind in workload_kinds

containers contains c if {
	is_workload
	some c in input.spec.template.spec.containers
}

# Тег образа обязан быть полным SHA коммита: такой тег не перезаписывается,
# а по нему однозначно определяется исходный код выпуска.
deny contains msg if {
	some c in containers
	not regex.match(`^ghcr\.io/batveta/alerts:[0-9a-f]{40}$`, c.image)
	msg := sprintf("%s/%s: образ %q должен иметь вид ghcr.io/batveta/alerts:<SHA коммита>", [input.kind, input.metadata.name, c.image])
}

deny contains msg if {
	some c in containers
	some section in ["requests", "limits"]
	some resource in ["cpu", "memory"]
	not c.resources[section][resource]
	msg := sprintf("%s/%s: у контейнера %s не задан resources.%s.%s", [input.kind, input.metadata.name, c.name, section, resource])
}

deny contains msg if {
	some c in containers
	some probe in ["readinessProbe", "livenessProbe"]
	not c[probe]
	msg := sprintf("%s/%s: у контейнера %s не задана проба %s", [input.kind, input.metadata.name, c.name, probe])
}

deny contains msg if {
	is_workload
	not input.spec.template.spec.securityContext.runAsNonRoot == true
	msg := sprintf("%s/%s: требуется securityContext.runAsNonRoot: true", [input.kind, input.metadata.name])
}

deny contains msg if {
	some c in containers
	not c.securityContext.allowPrivilegeEscalation == false
	msg := sprintf("%s/%s: у контейнера %s требуется allowPrivilegeEscalation: false", [input.kind, input.metadata.name, c.name])
}

# Одна реплика не допускает обновления и отказа пода без перерыва в обслуживании.
deny contains msg if {
	is_workload
	object.get(input.spec, "replicas", 1) < 2
	msg := sprintf("%s/%s: требуется не менее двух реплик", [input.kind, input.metadata.name])
}

deny contains msg if {
	some label in required_labels
	not input.metadata.labels[label]
	msg := sprintf("%s/%s: отсутствует метка %s", [input.kind, input.metadata.name, label])
}

deny contains msg if {
	is_workload
	some label in required_labels
	not input.spec.template.metadata.labels[label]
	msg := sprintf("%s/%s: в шаблоне пода отсутствует метка %s", [input.kind, input.metadata.name, label])
}

deny contains msg if {
	not input.metadata.namespace in allowed_namespaces
	msg := sprintf("%s/%s: namespace должен быть одним из %v", [input.kind, input.metadata.name, allowed_namespaces])
}
