package main

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/sljivkov/godis/resp"
	"github.com/sljivkov/godis/store"
)

type Handler struct {
	s store.Storer
}

func NewHandler(storer store.Storer) Handler {
	return Handler{
		storer,
	}
}

func (h *Handler) handle(r *bufio.Reader) ([]byte, error) {
	numOfArgs, err := readLine(r)
	if err != nil {
		return nil, err
	}

	num, err := strconv.Atoi(numOfArgs[1:])
	if err != nil {
		return nil, err
	}

	args, err := getArgs(num, r)
	if err != nil {
		return nil, err
	}

	switch strings.ToUpper(args[0]) {
	case "PING":
		return []byte("+PONG\r\n"), nil
	case "GET":
		return h.get(args[1:]), nil
	case "SET":
		return h.set(args[1:]), nil
	default:
		return resp.Error("method not supported" + args[0]), nil
	}
}

func getArgs(num int, r *bufio.Reader) ([]string, error) {
	args := make([]string, 0)
	for range num {
		line, err := readLine(r)
		length, err := strconv.Atoi(line[1:])
		if err != nil {
			return nil, err
		}

		buff := make([]byte, length+2)
		if _, err := io.ReadFull(r, buff); err != nil {
			return nil, err
		}

		args = append(args, string(buff[:length]))
	}

	return args, nil
}

func (h *Handler) get(args []string) []byte {
	if len(args) != 1 {
		return resp.Error("wrong number of args")
	}

	key := args[0]

	value, err := h.s.Get(key)
	if err != nil {
		if errors.Is(err, store.ErrKeyDoesNotExist) {
			return resp.Null()
		}

		return resp.Error(err.Error())
	}

	return resp.Bulk(value)
}

func (h *Handler) set(args []string) []byte {
	if len(args) != 2 {
		return resp.Error("wrong number of args")
	}

	key, value := args[0], args[1]

	err := h.s.Set(key, value)
	if err != nil {
		return resp.Error(err.Error())
	}

	return resp.OK()
}

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}

	line = strings.TrimSuffix(line, "\r\n")

	return line, nil
}
