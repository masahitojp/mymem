package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13.1 WASIX32 guest binary.
const GuestSHA256 = "f07e005107ee7b9f24de0380df3fa1cf36f1a424f78c6f43ee3dab2f1ac6c292"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
