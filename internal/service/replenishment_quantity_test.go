package service

import (
	"testing"
	"time"
)

// TestReplenishmentQuantityCoversShortfallPlusBuffer describes the expected
// quantity on an auto-generated replenishment request.
//
// Input: spare parts with a known stock and safety line are consumed until they
// drop below the safety line.
//
// Expected output: the generated request always orders enough to lift the stock
// back to the safety line and to keep the standard 10-unit buffer on top of it,
// i.e. quantity = safety_line - stock + 10.  The quantity must always be
// strictly positive, and the deeper the shortage the larger the quantity.
func TestReplenishmentQuantityCoversShortfallPlusBuffer(t *testing.T) {
	cases := []struct {
		name       string
		partID     string
		stock      int
		safetyLine int
		consume    int
		wantStock  int
		wantQty    int
	}{
		{name: "shallow shortage", partID: "part-fuse", stock: 5, safetyLine: 3, consume: 3, wantStock: 2, wantQty: 11},
		{name: "stock fully drained", partID: "part-cell", stock: 20, safetyLine: 10, consume: 20, wantStock: 0, wantQty: 20},
		{name: "deep shortage", partID: "part-bms", stock: 30, safetyLine: 25, consume: 28, wantStock: 2, wantQty: 33},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, _ := newTestService(30 * time.Minute)
			if _, err := svc.AddSparePart(tc.partID, tc.name, "pcs", tc.stock, tc.safetyLine); err != nil {
				t.Fatalf("add spare part: %v", err)
			}

			part, req, err := svc.ConsumePart(tc.partID, tc.consume)
			if err != nil {
				t.Fatalf("consume %d: %v", tc.consume, err)
			}
			if part.Stock != tc.wantStock {
				t.Fatalf("expected stock %d, got %d", tc.wantStock, part.Stock)
			}
			if req == nil {
				t.Fatalf("expected a replenishment request for stock %d below safety line %d",
					part.Stock, tc.safetyLine)
			}
			if req.Quantity <= 0 {
				t.Fatalf("replenishment quantity must be positive, got %d", req.Quantity)
			}
			if req.Quantity != tc.wantQty {
				t.Fatalf("expected replenishment quantity %d (safety_line %d - stock %d + 10 buffer), got %d",
					tc.wantQty, tc.safetyLine, part.Stock, req.Quantity)
			}
			if got := part.Stock + req.Quantity; got != tc.safetyLine+10 {
				t.Fatalf("stock %d plus ordered %d must reach safety line %d plus the 10-unit buffer, got %d",
					part.Stock, req.Quantity, tc.safetyLine, got)
			}
		})
	}
}

// TestInventoryScanReplenishmentQuantity covers the same quantity rule on the
// periodic inventory scan path, where a part is already below its safety line
// without any consumption happening first.
func TestInventoryScanReplenishmentQuantity(t *testing.T) {
	svc, _, _ := newTestService(30 * time.Minute)
	if _, err := svc.AddSparePart("part-contactor", "Contactor", "pcs", 2, 25); err != nil {
		t.Fatalf("add spare part: %v", err)
	}

	reqs := svc.CheckInventory()
	if len(reqs) != 1 {
		t.Fatalf("expected 1 replenishment request from the inventory scan, got %d", len(reqs))
	}
	if reqs[0].Quantity != 33 {
		t.Fatalf("expected replenishment quantity 33 (safety_line 25 - stock 2 + 10 buffer), got %d",
			reqs[0].Quantity)
	}

	listed := svc.ListReplenishmentRequests()
	if len(listed) != 1 {
		t.Fatalf("expected 1 stored replenishment request, got %d", len(listed))
	}
	if listed[0].Quantity != 33 {
		t.Fatalf("expected stored quantity 33, got %d", listed[0].Quantity)
	}
	if listed[0].PartID != "part-contactor" {
		t.Fatalf("expected request for part-contactor, got %s", listed[0].PartID)
	}
}
