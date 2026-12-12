package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13 WASIX32 guest binary.
const GuestSHA256 = "8d7e68e92d09292cb1c11befa0f2e3e44aeca4f89f47c338f77ae9556ea8de6f"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
