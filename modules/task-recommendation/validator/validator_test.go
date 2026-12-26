package validator

import "testing"

func TestValidateTask(t *testing.T) {
	graph := DefaultDependencyGraph()
	contracts := DefaultContracts()

	t.Run("no selected capabilities", func(t *testing.T) {
		res := ValidateTask("any", nil, graph, contracts)
		if res.Status != StatusIncomplete {
			t.Fatalf("expected incomplete, got %s", res.Status)
		}
	})

	t.Run("complete read-only task", func(t *testing.T) {
		res := ValidateTask("get orders", []string{"shopee.get_order_list", "shopee.get_order_detail"}, graph, contracts)
		if res.Status != StatusComplete {
			t.Fatalf("expected complete, got %s (%s)", res.Status, res.Explanation)
		}
	})

	t.Run("missing required dependency", func(t *testing.T) {
		res := ValidateTask("get order details", []string{"shopee.get_order_detail"}, graph, contracts)
		if res.Status != StatusIncomplete || len(res.MissingDependencies) == 0 {
			t.Fatalf("expected incomplete with missing dependency, got %+v", res)
		}
	})

	t.Run("optional dependency omitted still passes", func(t *testing.T) {
		res := ValidateTask("update stock", []string{"shopee.update_stock"}, graph, contracts)
		if res.Status != StatusRequiresConfirmation {
			t.Fatalf("expected requires_confirmation for WRITE without optional dep, got %s", res.Status)
		}
	})

	t.Run("unknown capability contract", func(t *testing.T) {
		res := ValidateTask("custom", []string{"custom.unknown_cap"}, graph, contracts)
		if res.Status != StatusUnknown {
			t.Fatalf("expected unknown, got %s", res.Status)
		}
	})
}
