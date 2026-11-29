package credito

import "testing"

func TestCalendario(t *testing.T) {
	const monto int64 = 1_000_000            // $10,000.00 en centavos
	pagos, err := Calendario(monto, 300, 12) // 3% mensual, 12 meses
	if err != nil {
		t.Fatal(err)
	}
	if len(pagos) != 12 {
		t.Fatalf("pagos = %d, quiero 12", len(pagos))
	}
	var capital int64
	for i, p := range pagos {
		if p.Capital+p.Interes != p.Cuota {
			t.Errorf("pago %d: capital + interés != cuota", i+1)
		}
		capital += p.Capital
	}
	if capital != monto {
		t.Errorf("capital = %d, quiero %d", capital, monto)
	}
	if pagos[11].Saldo != 0 {
		t.Errorf("saldo final != 0")
	}
}
