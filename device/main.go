package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type RegisterMessage struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func main() {
	opts := mqtt.NewClientOptions()
	opts.AddBroker("tcp://localhost:1883")
	opts.SetClientID(fmt.Sprintf("device-%d", time.Now().UnixNano()))

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	log.Println("Device simulator connected to MQTT")

	if token := client.Subscribe("switch/register", 0, func(c mqtt.Client, m mqtt.Message) {
		handleRegister(c, m)
	}); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	if token := client.Subscribe("switch/+/set", 0, handleSet); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	select {}
}

func handleRegister(client mqtt.Client, msg mqtt.Message) {
	log.Printf("REGISTER received: %s", string(msg.Payload()))

	var data RegisterMessage
	err := json.Unmarshal(msg.Payload(), &data)
	if err != nil {
		log.Println("Invalid register message")
		return
	}

	log.Printf("Registering device: %s (%s)", data.Name, data.ID)

	time.Sleep(500 * time.Millisecond)

	client.Publish("switch/ack", 0, false, data.ID)

	log.Printf("ACK sent for %s", data.ID)
}

func handleSet(client mqtt.Client, msg mqtt.Message) {
	log.Printf("SET received: %s -> %s", msg.Topic(), string(msg.Payload()))

	var id string
	fmt.Sscanf(msg.Topic(), "switch/%s/set", &id)

	state := string(msg.Payload())

	log.Printf("Device %s changing state to %s", id, state)

	response := fmt.Sprintf(`{"id":"%s","state":"%s"}`, id, state)
	topic := fmt.Sprintf("switch/%s/state", id)

	client.Publish(topic, 0, false, response)

	log.Printf("STATE sent: %s", response)
}
