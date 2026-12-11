"""Fixture API inspired by shibukawa/pgmem (MIT); see bundled notices."""
import pytest

from . import start, PrepareCommand
from ._prepare import _run_command
from ._pytest_owner import _Owner, _owner


def pytest_addoption(parser):
    parser.addini("mymem_route_profiles", "Registered test routing profile: name = host:port/schema", type="linelist", default=[])
    parser.addini("mymem_route_drivers", "Opt-in routing drivers", type="args", default=["pymysql"])
    parser.addoption("--mymem-route", action="append", default=[],
                     help="Register name=host:port/schema before application imports")


def pytest_configure(config):
    config._mymem_entry_owner = _Owner()
    config.addinivalue_line("markers", "shadow_mysql: use an independent DB and redirect registered application connections")



@pytest.hookimpl(hookwrapper=True)
def pytest_fixture_setup(fixturedef, request):
    outcome = yield
    # Observe only the named preparation boundary; never replace its result/error.
    if fixturedef.argname == 'mymem_prepare' and outcome.excinfo is not None:
        _owner(request.config).fail('prepare', outcome.excinfo[1])


def pytest_sessionfinish(session):
    # xdist workers have no terminal reporter. Send bounded owner state, not
    # exception objects or command output, for the master's final summary.
    if hasattr(session.config, 'workeroutput'):
        session.config.workeroutput['mymem_entry'] = _owner(session.config).summary()


@pytest.hookimpl(optionalhook=True)
def pytest_testnodedown(node, error):
    summary = node.workeroutput.get('mymem_entry')
    if summary is not None:
        config = node.config
        if not hasattr(config, '_mymem_entry_workers'):
            config._mymem_entry_workers = {}
        config._mymem_entry_workers[node.gateway.id] = summary


def pytest_terminal_summary(terminalreporter):
    config = terminalreporter.config
    summaries = {'local': _owner(config).summary(), **getattr(config, '_mymem_entry_workers', {})}
    summaries = {name: value for name, value in summaries.items() if value['records']}
    if summaries:
        terminalreporter.section('mymem entry failures')
        for name, value in summaries.items():
            for stage, error_type in value['records']:
                terminalreporter.write_line(f'{name} mymem {stage}: {error_type}; original error retained in pytest reports; next: inspect original error; application cause may be unknown')
            cleanup = ('unconfirmed; inspect original cleanup/capture errors'
                       if value['uncertain'] or value['active'] else 'entry-owned finalizers completed')
            terminalreporter.write_line(f'{name}: admission=stopped for this worker; cleanup=' + cleanup)


def pytest_collection_modifyitems(items):
    for item in items:
        for marker in item.iter_markers("shadow_mysql"):
            if marker.args or marker.kwargs:
                raise pytest.UsageError("shadow_mysql accepts no arguments; prepare via mymem_prepare. live/shared modes are not implemented.")


@pytest.fixture(autouse=True)
def _shadow_mysql(request):
    if request.node.get_closest_marker("shadow_mysql") is not None:
        request.getfixturevalue("mymem_app_db")
    yield


def _profile_definitions(lines):
    from urllib.parse import unquote, urlsplit
    from .routing import Profile
    profiles = {}
    for line in lines:
        name, separator, endpoint = line.partition("=")
        name = name.strip()
        if not separator or not name or name in profiles:
            raise ValueError("use one unique name = host:port/schema profile")
        try:
            value = urlsplit("//" + endpoint.strip())
            if value.username is not None or value.password is not None or value.query or value.fragment:
                raise ValueError("credentials/options are not allowed")
            profiles[name] = Profile(value.hostname, value.port, unquote(value.path[1:], errors="strict"))
        except (ValueError, UnicodeError):
            raise ValueError("Use host:port/schema without credentials or extra options.") from None
    return profiles


@pytest.hookimpl(hookwrapper=True, tryfirst=True)
def pytest_load_initial_conftests(early_config, parser, args):
    lines = list(early_config.getini("mymem_route_profiles"))
    lines.extend(getattr(early_config.known_args_namespace, "mymem_route", []))
    if not lines:
        yield
        return
    from .routing import install, _attach_cleanup
    try:
        registry = install(profiles=_profile_definitions(lines),
                           drivers=tuple(early_config.getini("mymem_route_drivers")))
    except (ValueError, TypeError, RuntimeError) as error:
        # Do not include rejected config text: it might contain credentials.
        raise pytest.UsageError("mymem routing could not start; use name=host:port/schema and a tested driver. Inspect the chained cause.") from error
    early_config._mymem_router = registry
    early_config.add_cleanup(registry.close)
    outcome = yield
    if outcome.excinfo is not None:
        try:
            registry.close()
        except BaseException as cleanup:
            _attach_cleanup(outcome.excinfo[1], cleanup)


@pytest.fixture(scope="session")
def mymem_router(pytestconfig):
    registry = getattr(pytestconfig, "_mymem_router", None)
    if registry is None:
        raise pytest.UsageError("Declare mymem_route_profiles in pytest configuration before using shadow_mysql or mymem_app_db.")
    return registry


@pytest.fixture(scope="session")
def mymem_sqlalchemy_engines():
    """Override with quiescent, test-owned SQLAlchemy engines to register."""
    return ()


@pytest.fixture
def mymem_app_db(request, mymem_router, mymem_sqlalchemy_engines, mymem_fork):
    owner = _owner(request.config)
    profile = next(iter(mymem_router.profiles))
    with owner.operation('routing'):
        for engine in mymem_sqlalchemy_engines:
            mymem_router.register_engine(engine, profile=profile, ownership="test")
    with owner.context(lambda: mymem_router.bind(profile, mymem_fork), 'routing'):
        yield mymem_fork
    with owner.operation('routing disconnect', cleanup=True):
        mymem_fork.wait_disconnected()


@pytest.fixture(scope="session")
def mymem_options():
    return {}


@pytest.fixture(scope="session")
def mymem_server(request, mymem_options):
    owner = _owner(request.config)
    owner.guard()
    with owner.context(lambda: start(**mymem_options), 'start') as server:
        yield server


@pytest.fixture(scope="session")
def mymem_prepare():
    """Return None, a callback accepting the source DB, or PrepareCommand."""
    return None


@pytest.fixture(scope="session")
def mymem_max_forks():
    """Override with a positive per-worker Snapshot cap; None selects auto."""
    return None


@pytest.fixture(scope="session")
def mymem_fork_timeout():
    """Finite capacity-wait deadline for each supplied test child, in seconds."""
    return 30


@pytest.fixture(scope="session")
def mymem_snapshot(request, mymem_server, mymem_prepare,
                      mymem_max_forks, mymem_fork_timeout):
    owner = _owner(request.config)
    owner.guard()
    from ._forklimit import capacity, wait_nanoseconds
    with owner.operation('options'):
        capacity(mymem_max_forks)
        wait_nanoseconds(mymem_fork_timeout, allow_none=False)
    with owner.operation('prepare'):
        if isinstance(mymem_prepare, PrepareCommand):
            _run_command(mymem_prepare, mymem_server, request.config.rootpath)
        elif mymem_prepare is not None:
            if not callable(mymem_prepare):
                raise pytest.UsageError("mymem_prepare must return None, a callable accepting the preparation DB, or PrepareCommand.")
            mymem_prepare(mymem_server)  # Existing return values remain ignored.
    with owner.operation('disconnect'):
        mymem_server.wait_disconnected()
    with owner.context(lambda: mymem_server.snapshot(max_forks=mymem_max_forks), 'capture') as saved:
        yield saved


@pytest.fixture
def mymem_fork(request, mymem_snapshot, mymem_fork_timeout):
    owner = _owner(request.config)
    owner.guard()
    def acquire():
        from ._forklimit import wait_nanoseconds
        wait_nanoseconds(mymem_fork_timeout, allow_none=False)
        return mymem_snapshot.fork(timeout=mymem_fork_timeout)
    with owner.context(acquire, 'acquire') as fork:
        yield fork


@pytest.fixture
def mymem_connection_info(mymem_fork):
    return mymem_fork.connection_info()
