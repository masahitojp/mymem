"""Disable only DNS SRV discovery in the disposable WASIX MySQL client build."""
from pathlib import Path

def replace(name, before, after):
    path = Path(name)
    contents = path.read_text()
    if contents.count(before) != 1:
        raise SystemExit(f"unexpected MySQL source in {name}")
    path.write_text(contents.replace(before, after))

replace(
    "libmysql/CMakeLists.txt",
    "SET(HAVE_DNS_SRV 0)\nIF(WIN32)",
    "SET(HAVE_DNS_SRV 0)\n"
    'OPTION(WITHOUT_WASIX_DNS_SRV "Disable DNS SRV client discovery on WASIX" OFF)\n'
    "IF(WITHOUT_WASIX_DNS_SRV)\n"
    '  IF(NOT CMAKE_SYSTEM_NAME STREQUAL "WASIX")\n'
    '    MESSAGE(FATAL_ERROR "WITHOUT_WASIX_DNS_SRV requires WASIX")\n'
    "  ENDIF()\n"
    "  ADD_COMPILE_DEFINITIONS(MYSQL_WASIX_NO_DNS_SRV)\n"
    '  MESSAGE(STATUS "DNS SRV client discovery disabled for WASIX")\n'
    "ELSEIF(WIN32)",
)
replace(
    "libmysql/CMakeLists.txt",
    "IF(HAVE_DNS_SRV EQUAL 0)",
    "IF(HAVE_DNS_SRV EQUAL 0 AND NOT WITHOUT_WASIX_DNS_SRV)",
)
p = Path("libmysql/dns_srv.cc")
source = p.read_text()
start = source.index('#else\n\n#error "No DNS SRV Support detected')
end = source.index("\n/**", start)
p.write_text(source[:start] + '''#elif defined(MYSQL_WASIX_NO_DNS_SRV)
static bool get_dns_srv(Dns_srv_data &, const char *, int &error) {
  error = -1;
  return true;
}
#else
#error "No DNS SRV Support detected for your OS. Consider adjusting Cmake."
#endif
''' + source[end:])
