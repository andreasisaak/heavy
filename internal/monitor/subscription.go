package monitor

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/andreasisaak/heavy/internal/daemon"
	"github.com/andreasisaak/heavy/internal/protocol"
)

type lost string

func (l lost) Error() string { return string(l) }

func follow(ctx context.Context, deps Dependencies, whom target, subscribed func() error) error {
	connection, err := deps.Connect()
	var refused *daemon.RefusedError
	if errors.As(err, &refused) {
		return refused
	}
	if err != nil {
		return lost(fmt.Sprintf("reaching the daemon failed (%v)", err))
	}
	defer connection.Close()
	defer context.AfterFunc(ctx, func() { connection.Close() })()
	request := whom.subscription()
	if err := connection.Send(protocol.Message{Type: protocol.TypeSubscribe, Subscribe: &request}); err != nil {
		return lost(fmt.Sprintf("lost the daemon (%v)", err))
	}
	if _, err := expect(connection, protocol.TypeSubscribe); err != nil {
		return err
	}
	if err := subscribed(); err != nil {
		return err
	}
	for {
		if err := deliver(connection, deps, whom); err != nil {
			return err
		}
	}
}

func deliver(connection *daemon.Connection, deps Dependencies, whom target) error {
	message, err := expect(connection, protocol.TypeEvent)
	if err != nil {
		return err
	}
	here, err := whom.place(deps.StateDirectory)
	if err != nil {
		return err
	}
	if !here.wants(*message.Event) {
		return nil
	}
	return notify(deps.Stdout, message.Event.Line)
}

func expect(connection *daemon.Connection, want string) (protocol.Message, error) {
	message, err := connection.Receive()
	switch {
	case err != nil:
		return protocol.Message{}, lost(fmt.Sprintf("lost the daemon (%v)", err))
	case message.Type == protocol.TypeError:
		return protocol.Message{}, lost(fmt.Sprintf("the daemon refused the subscription (%s)", message.Error.Text))
	case message.Type != want:
		return protocol.Message{}, lost(fmt.Sprintf("expected %s message from the daemon, got %s message", article(want), article(message.Type)))
	}
	return message, nil
}

func article(word string) string {
	if strings.ContainsAny(word[:1], "aeiou") {
		return "an " + word
	}
	return "a " + word
}
