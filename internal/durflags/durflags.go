package durflags
const flagDurable = 0x1
func IsDurable(flags byte) bool { return flags&flagDurable != 0 }
