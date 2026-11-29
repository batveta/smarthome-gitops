# Правила для плана Terraform в формате JSON (terraform show -json <план>).
package terraform

import rego.v1

required_labels := ["org.bstu.course", "org.bstu.variant", "org.bstu.slug"]

# Удаление namespace уничтожает все объекты в нём, в том числе управляемые Argo CD.
deny contains msg if {
	some change in input.resource_changes
	change.type == "kubernetes_namespace"
	"delete" in change.change.actions
	msg := sprintf("%s: план удаляет namespace", [change.address])
}

deny contains msg if {
	some change in input.resource_changes
	change.change.after != null
	some label in required_labels
	not change.change.after.metadata[0].labels[label]
	msg := sprintf("%s: отсутствует метка %s", [change.address, label])
}
