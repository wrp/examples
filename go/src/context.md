
There are 3 contexts which can be Single-value, or Two-valued.

Map Lookups:
	val := m[key]       // (Returns value or zero value)
	val, ok := m[key]   //(Returns value + existence boolean)
Type Assertions:
	f := interfaceVar.(Float64)   // (Panics if the type assertion fails)
	f, ok := interfaceVar.(Float64)   // (Returns zero-value + success boolean; safe)
Channel Receives:
	msg := <-ch  // (Blocks/reads next message or returns zero value if closed)
	msg, open := <-ch   // (Returns message + boolean indicating if the channel is still open)
