package utils

import (
	"fmt"
	"log"
	"sdle/src/router"
	"time"

	"github.com/pebbe/zmq4"
)

const (
	HEARTBEAT   = "HEARTBEAT"
	TIMEOUT     = 2
	PORT_OFFSET = 2
)

func SendHeartbeats(address string) {
	publisher, err := zmq4.NewSocket(zmq4.PUB)
	if err != nil {
		log.Fatal(err)
	}

	err = publisher.Bind(address)
	if err != nil {
		log.Fatal(err)
	}
	heartbeatInterval := time.Second * TIMEOUT

	go func() {
		fmt.Println("Proxy started. Sending heartbeats...")
		for {
			if _, err := publisher.Send(HEARTBEAT, 0); err != nil {
				log.Println("Failed to send heartbeat:", err)
			}
			time.Sleep(heartbeatInterval)
		}
	}()
}

func MonitorHeartbeats(rm *router.RouterMngr) {
	subscriber, err := zmq4.NewSocket(zmq4.SUB)
	if err != nil {
		log.Fatal(err)
	}

	address := fmt.Sprintf("tcp://127.0.0.1:%d", rm.GetCurrentRouter()+2)
	err = subscriber.Connect(address)
	if err != nil {
		log.Fatal(err)
	}

	err = subscriber.SetSubscribe("")
	if err != nil {
		log.Fatal(err)
	}
	subscriber.SetRcvtimeo(time.Second * TIMEOUT * 2)

	go func() {
		for {
			msg, err := subscriber.Recv(0)
			if err != nil && rm.IsOnline() && rm.AllRoutersVisited() {
				rm.SetConnectionStatus(false)
				rm.ResetRouters()
			} else if err != nil && rm.IsOnline() {
				subscriber.Disconnect(fmt.Sprintf("tcp://127.0.0.1:%d", rm.GetCurrentRouter()+PORT_OFFSET))

				if err = rm.SwitchRouter(); err != nil {
					fmt.Println(err)
					rm.SetConnectionStatus(false)
					return
				}

				subscriber.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", rm.GetCurrentRouter()+PORT_OFFSET))
				continue
			}
			if msg == HEARTBEAT {
				if !rm.IsOnline() {
					rm.SetConnectionStatus(true)
				}
				continue
			}
		}
	}()
}
