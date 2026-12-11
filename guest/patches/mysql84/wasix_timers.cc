#include "my_timer.h"

#include <pthread.h>

#include <cerrno>
#include <chrono>
#include <condition_variable>
#include <mutex>
#include <new>

using Clock = std::chrono::steady_clock;

struct Wasix_timer_state {
  my_timer_t *owner;
  Clock::time_point deadline;
  Wasix_timer_state *next = nullptr;
};

namespace {
std::mutex mutex;
std::condition_variable changed;
Wasix_timer_state *pending = nullptr;
my_timer_t *dispatching = nullptr;
pthread_t worker;
bool started = false;
bool stopping = false;

// The queue is ordered by deadline. The caller holds mutex.
bool remove_pending(Wasix_timer_state *entry) {
  auto **link = &pending;
  while (*link && *link != entry) link = &(*link)->next;
  if (!*link) return false;
  *link = entry->next;
  entry->next = nullptr;
  return true;
}

void *notify_loop(void *) {
  std::unique_lock lock(mutex);
  while (!stopping) {
    if (!pending) {
      changed.wait(lock);
      continue;
    }
    const auto deadline = pending->deadline;
    if (Clock::now() < deadline) {
      changed.wait_until(lock, deadline);
      continue;
    }
    auto *entry = pending;
    pending = entry->next;
    entry->next = nullptr;
    auto *timer = entry->owner;
    dispatching = timer;
    lock.unlock();
    timer->notify_function(timer);
    lock.lock();
    // The callback may have deleted its own timer.
    dispatching = nullptr;
    changed.notify_all();
  }
  return nullptr;
}
}  // namespace

int my_timer_initialize() {
  std::lock_guard lock(mutex);
  if (started) {
    errno = EALREADY;
    return -1;
  }
  stopping = false;
  const int result = pthread_create(&worker, nullptr, notify_loop, nullptr);
  if (result != 0) {
    errno = result;
    return -1;
  }
  started = true;
  return 0;
}

void my_timer_deinitialize() {
  {
    std::lock_guard lock(mutex);
    if (!started) return;
    stopping = true;
    while (pending) remove_pending(pending);
    changed.notify_all();
  }
  pthread_join(worker, nullptr);
  std::lock_guard lock(mutex);
  started = false;
}

int my_timer_create(my_timer_t *timer) {
  timer->id = new (std::nothrow) Wasix_timer_state{timer, {}};
  if (timer->id) return 0;
  errno = ENOMEM;
  return -1;
}

int my_timer_set(my_timer_t *timer, unsigned long milliseconds) {
  std::lock_guard lock(mutex);
  if (!started || stopping || !timer->id) {
    errno = EINVAL;
    return -1;
  }
  auto *entry = timer->id;
  remove_pending(entry);
  if (milliseconds != 0) {
    const auto now = Clock::now();
    const auto limit = std::chrono::duration_cast<std::chrono::milliseconds>(
        Clock::time_point::max() - now);
    entry->deadline = milliseconds > static_cast<unsigned long>(limit.count())
                          ? Clock::time_point::max()
                          : now + std::chrono::milliseconds(milliseconds);
    auto **link = &pending;
    while (*link && (*link)->deadline <= entry->deadline) link = &(*link)->next;
    entry->next = *link;
    *link = entry;
  }
  changed.notify_all();
  return 0;
}

int my_timer_cancel(my_timer_t *timer, int *state) {
  std::lock_guard lock(mutex);
  if (!timer->id) {
    errno = EINVAL;
    return -1;
  }
  *state = remove_pending(timer->id);
  changed.notify_all();
  return 0;
}

void my_timer_delete(my_timer_t *timer) {
  std::unique_lock lock(mutex);
  auto *entry = timer->id;
  if (!entry) return;
  remove_pending(entry);
  if (dispatching == timer && !pthread_equal(pthread_self(), worker)) {
    changed.wait(lock, [timer] { return dispatching != timer; });
  }
  timer->id = nullptr;
  delete entry;
  changed.notify_all();
}
