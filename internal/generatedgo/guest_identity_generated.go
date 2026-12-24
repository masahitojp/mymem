package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13.1 WASIX32 guest binary.
const GuestSHA256 = "edb67f5657e791698c72e65b705e25fa89c6af1f4af4cd73b23740eb4927f412"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
