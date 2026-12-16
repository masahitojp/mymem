package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13.1 WASIX32 guest binary.
const GuestSHA256 = "253b17e8e7005dffcbfeff6a9e527c81b454ee6eaa17cfa1bc4238bca0779e09"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
