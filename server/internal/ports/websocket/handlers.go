package websocket

import (
	"ChatGo/internal/entities"
	"context"
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

type UseCase interface {
	GetHistoryMsg(ctx context.Context) ([]entities.Message, error)
	AddMsg(ctx context.Context, msg *entities.Message) error
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Пропускаем любой запрос
	},
}

// handlWS
func (s *ServerWS) handlWS(ctx context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			s.log.Errorf("handlWS Error when updating WebSocket connection: %v", err)
			return
		}
		defer conn.Close()

		s.mx.Lock()
		s.conns[conn] = struct{}{}
		s.mx.Unlock()

		defer func() {
			s.mx.Lock()
			delete(s.conns, conn)
			s.mx.Unlock()

			s.log.Infof("%v is disconnected", conn.RemoteAddr())
		}()
		// Отправляем историю сообщений новому пользователю

		if err = s.broadcastHistory(ctx, conn); err != nil {
			s.log.Errorf("handlWS Error transmitting message history: %v", err)
			return
		}

		s.receiver(ctx, conn)
	}
}

// receiver Принимает сообщение -> передает в рассылку (broadcaster)
func (s *ServerWS) receiver(ctx context.Context, conn *websocket.Conn) {
	for {
		msg := &entities.Message{}
		err := conn.ReadJSON(msg)
		if err != nil {
			closeErr, ok := err.(*websocket.CloseError)
			if ok {
				// клиент закрыл соединение корректно (CloseGoingAway)
				s.log.Infof("Connection to %v closed: code=%d, text=%s", conn.RemoteAddr(), closeErr.Code, closeErr.Text)
			} else {
				// любая другая ошибка чтения JSON, включая unexpected EOF / 1006
				s.log.Infof("Connection to %v disconnected (abnormal closure): %v", conn.RemoteAddr(), err)
			}
			break
		}

		s.log.Infof("Received message: %v", msg.String())

		s.mx.Lock()
		if err := s.app.AddMsg(ctx, msg); err != nil {
			s.mx.Unlock()
			s.log.Errorf("receiver Error saving a message in the database: %v", err)
			break
		}
		s.mx.Unlock()

		// Рассылаем сообщение подключенным клиентам
		go s.broadcaster(msg)
	}
}

// Рассылает сообщения
func (s *ServerWS) broadcaster(msg *entities.Message) {
	for conn := range s.conns {
		go func(conn *websocket.Conn) {
			if err := conn.WriteJSON(msg); err != nil {
				s.log.Errorf("broadcaster Error sending a message: %v", err)
				return
			}

		}(conn)
	}
}

// broadcastHistory Sending message history to a new connected client
func (s *ServerWS) broadcastHistory(ctx context.Context, conn *websocket.Conn) error {
	s.mx.RLock()
	msgs, err := s.app.GetHistoryMsg(ctx) // получили 10 сообщений
	s.mx.RUnlock()
	if err != nil {
		return fmt.Errorf("broadcastHistory Error Get message history: %w", err)
	}

	for _, msg := range msgs {
		err = conn.WriteJSON(msg)
		if err != nil {
			return fmt.Errorf("broadcastHistory Error sending message: %w", err)
		}
	}
	return nil
}
