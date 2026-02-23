package websocket

import (
	"ClientChatGo/internal/entities"
	"ClientChatGo/pkg/logger"
	"bufio"
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/gorilla/websocket"
	"golang.org/x/sync/errgroup"
)

func StartWebSocketClient(ctx context.Context, logg *logger.Logger) error {
	username, err := GetUsername()
	if err != nil {
		logg.Infof("error getting user name: %v", err)
		return err
	}

	u := url.URL{
		Scheme: "ws",
		Host:   "localhost:8085",
		Path:   "/",
	}
	logg.Infof("connecting to %s", u.String())

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		logg.Infof("error connecting to the server: %v", err)
		return err
	}

	c := NewClientWS(conn, username, logg)

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return c.reader(ctx)
	})

	g.Go(func() error {
		return c.broadcaster(ctx)
	})

	// тут нужно закрыть conn
	// Чего ждать? - Завершения контекста?
	go func() {
		<-ctx.Done()
		conn.Close()
		logg.Info("Websocket connection closed")
	}()

	// Ждем пока reader и broadcaster завершат работу
	if err := g.Wait(); err != nil {
		logg.Info("Ошибка из errGroup")
		logg.Info("По идее на этом этапе reader и broadcaster завершились")
	}
	return nil
}

func GetUsername() (string, error) {
	fmt.Print("Enter your name: ")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("GetUsername Console read error: %w", err)
	}
	userName := input[:len(input)-2] // убираем \r\n
	fmt.Printf("\033[1A\033[K")      // удаление строки и консоли
	return userName, nil
}

type ClientWS struct {
	conn *websocket.Conn
	name string
	logg *logger.Logger
}

func NewClientWS(conn *websocket.Conn, name string, logg *logger.Logger) *ClientWS {
	return &ClientWS{
		conn: conn,
		name: name,
		logg: logg,
	}
}

func (c *ClientWS) reader(ctx context.Context) error {
	//defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			c.logg.Info("End of the reader's work")
			return nil //
		default:
			msg := entities.Message{}
			err := c.conn.ReadJSON(&msg)
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					c.logg.Info(fmt.Sprintf("error: %v", err))
				}
				break
			}
			fmt.Printf("%v\n", msg.String())
		}
	}
}

func (c *ClientWS) broadcaster(ctx context.Context) error {
	//defer wg.Done()

	reader := bufio.NewReader(os.Stdin)
	msg := &entities.Message{
		UserName: c.name,
	}

	for {
		select {
		case <-ctx.Done():
			c.logg.Info("End of the broadcaster work")
			return nil
		default:
			// ====  ====  ====  ====  ====  ====  ====  ====  ====  ====  ====
			input, _ := reader.ReadString('\n') // TODO: Вот тут проблема, нужно что-то делать при завершении клиента
			fmt.Printf("\033[1A\033[K")         // удаление строки и консоли
			if len(input) > 2 {
				msg.Body = input[:len(input)-2]
			} else {
				continue
			}

			// ====  ====  ====  ====  ====  ====  ====  ====  ====  ====  ====

			err := c.conn.WriteJSON(msg)
			if err != nil {
				c.logg.Info(fmt.Sprintf("error write: %v", err))
				break
			}

		}
	}

}
