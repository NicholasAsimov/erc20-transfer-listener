package eth

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"go.uber.org/zap"
)

type Client struct {
	wsURL  string
	client *ethclient.Client
	logger *zap.Logger
}

func NewClient(wsURL string, logger *zap.Logger) (*Client, error) {
	client, err := ethclient.Dial(wsURL)
	if err != nil {
		return nil, fmt.Errorf("failed to dial ethereum: %w", err)
	}

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = client.NetworkID(ctx)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to ethereum network: %w", err)
	}

	logger.Info("Connected to Ethereum", zap.String("url", wsURL))

	return &Client{
		wsURL:  wsURL,
		client: client,
		logger: logger,
	}, nil
}

func (c *Client) GetClient() *ethclient.Client {
	return c.client
}

func (c *Client) Close() error {
	if c.client != nil {
		c.client.Close()
	}
	return nil
}
