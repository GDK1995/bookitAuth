package services

import (
	"bookitAuth/entitiesDTO"
	"encoding/json"
	"fmt"

	"github.com/streadway/amqp"
)

type EventService interface {
	PublishEvent(user entitiesDTO.UserServiceDTO)
}

type eventService struct {
	channel    *amqp.Channel
	exchange   string
	routingKey string
}

func NewEventService(ch *amqp.Channel, exchange string, routingKey string) EventService {
	return &eventService{
		channel:    ch,
		exchange:   exchange,
		routingKey: routingKey,
	}
}

func (eventService *eventService) PublishEvent(user entitiesDTO.UserServiceDTO) {
	body, _ := json.Marshal(user)

	err := eventService.channel.Publish(
		eventService.exchange,
		eventService.routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		fmt.Println("ошибка публикаций")
	} else {
		fmt.Println("успешно опубликовано")
	}
}
