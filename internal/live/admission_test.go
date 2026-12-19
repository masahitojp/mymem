package live

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestAdmissionWait(t *testing.T) {
	for _, event := range []string{"release", "timeout", "reset", "close", "draining"} {
		t.Run(event, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := &connection{}
				e := &Endpoint{
					factory: Factory{AdmissionWait: time.Second},
					child:   &echoChild{limit: 1},
					clients: map[*connection]struct{}{c: {}},
					status:  Status{State: "ready"},
					changed: make(chan struct{}),
				}
				result := make(chan bool, 1)
				go func() {
					e.mu.Lock()
					defer e.mu.Unlock()
					result <- e.canAdmitLocked()
				}()
				synctest.Wait()
				select {
				case <-result:
					t.Fatal("did not wait")
				default:
				}
				if event != "timeout" {
					e.mu.Lock()
					delete(e.clients, c)
					switch event {
					case "reset":
						e.status.Generation++
					case "close":
						e.status.State = "closed"
					case "draining":
						e.status.State = "draining"
					}
					e.signal()
					e.mu.Unlock()
				}
				if admitted := <-result; admitted != (event == "release") {
					t.Fatalf("admitted=%t", admitted)
				}
			})
		})
	}
}
