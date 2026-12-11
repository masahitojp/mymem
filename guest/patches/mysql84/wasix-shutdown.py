"""Route internal SQL shutdown through the server's existing shutdown worker."""
from pathlib import Path

def edit(filename, replacements):
    path = Path(filename)
    source = path.read_text()
    for before, after in replacements:
        assert source.count(before) == 1, (filename, before)
        source = source.replace(before, after)
    path.write_text(source)

edit("sql/mysqld.cc", [
    ("mysql_cond_t COND_start_signal_handler;\n", """mysql_cond_t COND_start_signal_handler;

#if defined(__wasi__) && defined(__wasm32__)
// The WASIX libc does not provide a working sigwaitinfo. Reuse the signal
// worker for internal requests, with its startup mutex protecting the queue.
static int wasix_pending_signal = 0;

static void wasix_request_signal(int sig) {
  mysql_mutex_lock(&LOCK_start_signal_handler);
  if (wasix_pending_signal == 0) wasix_pending_signal = sig;
  mysql_cond_broadcast(&COND_start_signal_handler);
  mysql_mutex_unlock(&LOCK_start_signal_handler);
}
#endif
"""),
    ("  if (pthread_kill(signal_thread_id.thread, SIGUSR2)) {", """#if defined(__wasi__) && defined(__wasm32__)
  wasix_request_signal(SIGUSR2);
#else
  if (pthread_kill(signal_thread_id.thread, SIGUSR2)) {"""),
    ('''    return true;
  }
#endif
  return false;
}

void kill_mysql''', '''    return true;
  }
#endif
#endif
  return false;
}

void kill_mysql'''),
    ("  if (pthread_kill(signal_thread_id.thread, SIGTERM)) {", """#if defined(__wasi__) && defined(__wasm32__)
  wasix_request_signal(SIGTERM);
#else
  if (pthread_kill(signal_thread_id.thread, SIGTERM)) {"""),
    ('''  }
#endif
  DBUG_PRINT("quit", ("After pthread_kill"));''','''  }
#endif
#endif
  DBUG_PRINT("quit", ("After pthread_kill"));'''),
    ('''    pthread_kill(signal_thread_id.thread, SIGTERM);
    my_thread_join(&signal_thread_id, nullptr);''','''#if defined(__wasi__) && defined(__wasm32__)
    wasix_request_signal(SIGTERM);
#else
    pthread_kill(signal_thread_id.thread, SIGTERM);
#endif
    my_thread_join(&signal_thread_id, nullptr);'''),
    ('''    int sig = 0;
    int rc;
    bool error;
#ifdef __APPLE__''','''    int sig = 0;
    bool error;
#if defined(__wasi__) && defined(__wasm32__)
    siginfo_t sig_info{};
    sig_info.si_pid = getpid();
    mysql_mutex_lock(&LOCK_start_signal_handler);
    while (wasix_pending_signal == 0) {
      mysql_cond_wait(&COND_start_signal_handler, &LOCK_start_signal_handler);
    }
    sig = wasix_pending_signal;
    wasix_pending_signal = 0;
    mysql_mutex_unlock(&LOCK_start_signal_handler);
    error = false;
#elif defined(__APPLE__)
    int rc;'''),
    ('''    siginfo_t sig_info;
    while ((rc = sigwaitinfo''','''    siginfo_t sig_info;
    int rc;
    while ((rc = sigwaitinfo'''),
    ('''            if (pthread_kill(main_thread_id, SIGALRM)) {
              assert(false);
              break;
            }
            mysql_cond_wait(&COND_socket_listener_active,''','''#if !defined(__wasi__) || !defined(__wasm32__)
            if (pthread_kill(main_thread_id, SIGALRM)) {
              assert(false);
              break;
            }
#endif
            mysql_cond_wait(&COND_socket_listener_active,'''),
])
edit("sql/conn_handler/socket_connection.cc", [
    ('''  int retval = poll(&m_poll_info.m_fds[0], m_socket_vector.size(), -1);
#else
  m_select_info.m_read_fds = m_select_info.m_client_fds;
  int retval = select((int)m_select_info.m_max_used_connection,
                      &m_select_info.m_read_fds, nullptr, nullptr, nullptr);
#endif''','''#if defined(__wasi__) && defined(__wasm32__)
  // Recheck the shutdown flag even when no client wakes the listener.
  constexpr int timeout_ms = 100;
#else
  constexpr int timeout_ms = -1;
#endif
  int retval = poll(&m_poll_info.m_fds[0], m_socket_vector.size(), timeout_ms);
#else
  m_select_info.m_read_fds = m_select_info.m_client_fds;
#if defined(__wasi__) && defined(__wasm32__)
  struct timeval timeout {0, 100000};
  int retval = select((int)m_select_info.m_max_used_connection,
                      &m_select_info.m_read_fds, nullptr, nullptr, &timeout);
#else
  int retval = select((int)m_select_info.m_max_used_connection,
                      &m_select_info.m_read_fds, nullptr, nullptr, nullptr);
#endif
#endif'''),
    ('''  if (retval < 0 || connection_events_loop_aborted()) return nullptr;''','''  if (retval <= 0 || connection_events_loop_aborted()) return nullptr;'''),
])
