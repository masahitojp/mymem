package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13.1 WASIX32 guest binary.
const GuestSHA256 = "fdd2567bded10f2cdc599dcaa1bdb67659de45b1e4f15518791c2cd2bffb5f32"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
