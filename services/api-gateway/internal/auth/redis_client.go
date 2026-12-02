package auth

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ---- Lightweight stdlib Redis RESP2 client ---------------------------------

type redisRESPClient struct {
	addr     string
	password string
	db       int
	timeout  time.Duration
}

func newRedisRESPClient(rawURL string) (*redisRESPClient, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, err
	}
	addr := u.Host
	if addr == "" {
		return nil, errors.New("redis url missing host")
	}
	if !strings.Contains(addr, ":") {
		addr += ":6379"
	}
	var pass string
	if u.User != nil {
		pass, _ = u.User.Password()
	}
	db := 0
	if p := strings.TrimPrefix(u.Path, "/"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n >= 0 {
			db = n
		}
	}
	return &redisRESPClient{
		addr:     addr,
		password: pass,
		db:       db,
		timeout:  500 * time.Millisecond,
	}, nil
}

func (c *redisRESPClient) do(ctx context.Context, args ...string) (string, bool, error) {
	d := net.Dialer{Timeout: c.timeout}
	conn, err := d.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return "", false, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(c.timeout))
	rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))

	if c.password != "" {
		if _, _, err := writeAndReadRESP(rw, "AUTH", c.password); err != nil {
			return "", false, err
		}
	}
	if c.db > 0 {
		if _, _, err := writeAndReadRESP(rw, "SELECT", strconv.Itoa(c.db)); err != nil {
			return "", false, err
		}
	}
	return writeAndReadRESP(rw, args...)
}

func (c *redisRESPClient) setEX(ctx context.Context, key, val string, ttl time.Duration) error {
	secs := int(ttl.Seconds())
	if secs < 1 {
		secs = 1
	}
	_, _, err := c.do(ctx, "SET", key, val, "EX", strconv.Itoa(secs))
	return err
}

func (c *redisRESPClient) get(ctx context.Context, key string) (string, bool, error) {
	return c.do(ctx, "GET", key)
}

func (c *redisRESPClient) del(ctx context.Context, key string) error {
	_, _, err := c.do(ctx, "DEL", key)
	return err
}

func (c *redisRESPClient) incrWithExpire(ctx context.Context, key string, window time.Duration) (int64, error) {
	val, _, err := c.do(ctx, "INCR", key)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, err
	}
	if n == 1 {
		secs := int(window.Seconds())
		if secs < 1 {
			secs = 1
		}
		_, _, _ = c.do(ctx, "EXPIRE", key, strconv.Itoa(secs))
	}
	return n, nil
}

func writeAndReadRESP(rw *bufio.ReadWriter, args ...string) (string, bool, error) {
	fmt.Fprintf(rw, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(rw, "$%d\r\n%s\r\n", len(a), a)
	}
	if err := rw.Flush(); err != nil {
		return "", false, err
	}
	line, err := rw.ReadString('\n')
	if err != nil {
		return "", false, err
	}
	line = strings.TrimRight(line, "\r\n")
	if len(line) == 0 {
		return "", false, errors.New("empty redis response")
	}
	switch line[0] {
	case '+', ':':
		return line[1:], true, nil
	case '-':
		return "", false, errors.New(line[1:])
	case '$':
		n, err := strconv.Atoi(line[1:])
		if err != nil {
			return "", false, err
		}
		if n < 0 {
			return "", false, nil // Nil bulk string
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(rw, buf); err != nil {
			return "", false, err
		}
		return string(buf[:n]), true, nil
	default:
		return "", false, fmt.Errorf("unexpected resp prefix %q", line[0])
	}
}
