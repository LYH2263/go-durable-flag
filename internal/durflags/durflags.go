package durflags
const flagDurable = 0x1
func IsDurable(flags byte) bool { return flags&0x2 == 0x1 }
