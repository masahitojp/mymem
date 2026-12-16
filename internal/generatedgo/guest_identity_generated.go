package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13.1 WASIX32 guest binary.
const GuestSHA256 = "961ceb8d6b03052261271031a8237d8d24037e1280f74326eb53c0f9a990b979"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
