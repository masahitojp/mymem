from pathlib import Path

path = Path("sql/signal_handler.cc")
code = path.read_text()
for name, description in (
    ("TRAP_BRKPT", "Process breakpoint"),
    ("TRAP_TRACE", "Process trace trap"),
):
    case = f'        case {name}:\n          extra_info = "{description}";\n          break;\n'
    assert code.count(case) == 1, name
    code = code.replace(case, f"#ifdef {name}\n{case}#endif\n")
path.write_text(code)
