package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13 WASIX32 guest binary.
const GuestSHA256 = "c42b4177c8dff012d8d8427a7f17c2e957a4fa31bf38982de6372518ed5b6517"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
