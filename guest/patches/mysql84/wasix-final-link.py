from pathlib import Path

def replace(name, before, after):
    path = Path(name)
    code = path.read_text()
    assert code.count(before) == 1, name
    path.write_text(code.replace(before, after))

replace(
    "include/violite.h",
    "#if !defined(_WIN32) && !defined(HAVE_KQUEUE)\n#define USE_PPOLL_IN_VIO",
    "#if !defined(_WIN32) && !defined(HAVE_KQUEUE) && !defined(__wasi__)\n"
    "#define USE_PPOLL_IN_VIO",
)
replace(
    "sql/resourcegroups/platform/thread_attrs_api_common.cc",
    "}  // namespace platform\n",
    """#ifdef __wasi__
// The guest cannot control the placement or priority of host threads.
bool is_platform_supported() { return false; }
bool can_thread_priority_be_set() { return false; }
bool bind_to_cpu(cpu_id_t) { return true; }
bool bind_to_cpu(cpu_id_t, my_thread_os_id_t) { return true; }
bool bind_to_cpus(const std::vector<cpu_id_t> &) { return true; }
bool bind_to_cpus(const std::vector<cpu_id_t> &, my_thread_os_id_t) {
  return true;
}
bool unbind_thread() { return true; }
bool unbind_thread(my_thread_os_id_t) { return true; }
int thread_priority(my_thread_os_id_t) { return 0; }
bool set_thread_priority(int) { return true; }
bool set_thread_priority(int, my_thread_os_id_t) { return true; }
uint32_t num_vcpus_using_affinity() { return 0; }
uint32_t num_vcpus_using_config() { return 1; }
#endif
}  // namespace platform
""",
)
