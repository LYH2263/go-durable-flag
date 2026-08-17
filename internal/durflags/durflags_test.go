package durflags_test
import ("testing"; "github.com/LYH2263/go-durable-flag/internal/durflags")
func TestDurableFlag(t *testing.T) {
	if !durflags.IsDurable(0x1) { t.Fatal("not durable") }
	if durflags.IsDurable(0x2) { t.Fatal("wrong bit") }
}
