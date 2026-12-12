package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13 WASIX32 guest binary.
const GuestSHA256 = "2879730f9585904e311af3b6d58efc2e0ff0eca1aac8ee6122c594041f969fa7"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
