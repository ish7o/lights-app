package mqtt

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type StateMessage struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

type Client struct {
	client  mqtt.Client
	ackCh   chan string
	stateCh chan StateMessage
}

func NewClient(broker string) *Client {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID(fmt.Sprintf("api-%d", time.Now().UnixNano()))

	c := &Client{
		ackCh: make(chan string),
		stateCh: make(chan StateMessage),
	}

	opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
		log.Printf("Received: %s -> %s", msg.Topic(), string(msg.Payload()))

		if msg.Topic() == "switch/ack" {
			c.ackCh <- string(msg.Payload())
			return
		}

		var state StateMessage
		err := json.Unmarshal(msg.Payload(), &state)
		if err == nil {
			c.stateCh <- state
		}
	})

	c.client = mqtt.NewClient(opts)

	if token := c.client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	if token := c.client.Subscribe("switch/ack", 0, nil); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	return c
}

func (c *Client) PublishSet(id string, state string) {
	topic := fmt.Sprintf("switch/%s/set", id)
	c.client.Publish(topic, 0, false, state)
}

func (c *Client) PublishRegister(id string, name string) {
	payload := fmt.Sprintf(`{"id":"%s","name":"%s"}`, id, name)
	c.client.Publish("switch/register", 0, false, payload)
}

func (c *Client) WaitForAck(timeout time.Duration) (string, bool) {
	select {
	case id := <-c.ackCh:
		return id, true
	case <-time.After(timeout):
		return "", false
	}
}
