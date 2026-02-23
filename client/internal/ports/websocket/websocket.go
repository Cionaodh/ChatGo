package websocket

import (
	"ClientChatGo/internal/config"
	"ClientChatGo/internal/entities"
	"bufio"
	"context"
	"fmt"

	"ClientChatGo/pkg/logger"
	"net/url"
	"os"

	"github.com/gorilla/websocket"
	"golang.org/x/sync/errgroup"
)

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

func StartWebSocketClient(ctx context.Context, conf config.ClientConf, username string) error {
	logg, err := logger.GetLogger()
	if err != nil {
		return fmt.Errorf("logger error: %v", err)
	}
	defer logg.Sync()

	u := url.URL{
		Scheme: conf.Scheme,
		Host:   conf.Host,
		Path:   conf.Path,
	}
	logg.Infof("connecting to %s", u.String())

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("error connecting to the server: %v", err)
	}

	c := NewClientWS(conn, username, logg)

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return c.reader(ctx)
	})

	g.Go(func() error {
		return c.broadcaster(ctx)
	})

	// При завершении контекста закрываем соединение с сервером
	go func() {
		<-ctx.Done()
		conn.Close()
		logg.Info("Websocket connection closed")
	}()

	// Ждем пока reader и broadcaster завершат работу
	g.Wait() // Нет смысла логировать тут ошибку, т.к. вернется только первая ошибка, так что логировать ошибки придется внутри reader и broadcaster
	return nil
}

func (c *ClientWS) reader(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			c.logg.Info("The end of the reader() work")
			return nil //
		default:
			msg := entities.Message{}
			err := c.conn.ReadJSON(&msg)
			if err != nil {
				//if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				//	c.logg.Info(fmt.Sprintf("reader() ReadJSON error: %v", err))
				//	return err
				//}
				//c.logg.Warnf("Ошибка: ", err)
				//break

				c.logg.Info(fmt.Sprintf("reader() ReadJSON error: %v", err))
				return err

			}
			fmt.Printf("%v\n", msg.String()) // выводим в консоль прешедшее сообщение
		}
	}
}

func (c *ClientWS) broadcaster(ctx context.Context) error {
	reader := bufio.NewReader(os.Stdin)
	msg := &entities.Message{
		UserName: c.name,
	}

	for {
		select {
		case <-ctx.Done():
			c.logg.Info("The end of the broadcaster() work")
			return nil
		default:
			input, _ := reader.ReadString('\n') // TODO: Вот тут проблема, нужно что-то делать при завершении клиента (при завершении программы он ждет ввода '\n' и только после ввода в консоль завершается)
			fmt.Printf("\033[1A\033[K")         // удаление строки из консоли
			if len(input) > 2 {                 // Будет пропускать пустой ввод и различные спец. символы (например Ctrl+C)
				msg.Body = input[:len(input)-2] // не читает последние два символа ('/r/n') //TODO: поменять на замену strings.Replace()
			} else {
				continue
			}

			err := c.conn.WriteJSON(msg)
			if err != nil {
				c.logg.Info(fmt.Sprintf("broadcaster() error write: %v", err))
				break
			}

		}
	}

}
