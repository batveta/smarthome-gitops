package terraform

import rego.v1

labels := {"org.bstu.course": "RSIOT", "org.bstu.variant": "27", "org.bstu.slug": "230225-v27"}

change(actions, after) := {"resource_changes": [{
	"address": "kubernetes_namespace.stand",
	"type": "kubernetes_namespace",
	"change": {"actions": actions, "after": after},
}]}

test_create_with_labels_passes if {
	count(deny) == 0 with input as change(["create"], {"metadata": [{"labels": labels}]})
}

test_namespace_delete_denied if {
	count(deny) == 1 with input as change(["delete"], null)
}

test_namespace_replace_denied if {
	count(deny) == 1 with input as change(["delete", "create"], {"metadata": [{"labels": labels}]})
}

test_missing_labels_denied if {
	count(deny) == 3 with input as change(["create"], {"metadata": [{"labels": {}}]})
}
