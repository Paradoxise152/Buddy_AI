package cos

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/tencentyun/cos-go-sdk-v5"
)

type Client struct {
	client *cos.Client
	bucket string
	region string
	domain string
}

func NewClient(region, bucket, secretID, secretKey, domain string) *Client {
	u, _ := url.Parse(fmt.Sprintf("https://%s.cos.%s.myqcloud.com", bucket, region))
	b := &cos.BaseURL{BucketURL: u}
	c := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  secretID,
			SecretKey: secretKey,
		},
	})
	return &Client{
		client: c,
		bucket: bucket,
		region: region,
		domain: domain,
	}
}

// UploadFile uploads content to COS
// key: the object key (e.g., "avatars/user_1.jpg")
// reader: the file content
func (c *Client) UploadFile(ctx context.Context, key string, reader io.Reader) (string, error) {
	_, err := c.client.Object.Put(ctx, key, reader, nil)
	if err != nil {
		return "", err
	}
	return c.GetFileURL(key), nil
}

// DeleteFile deletes a file from COS
func (c *Client) DeleteFile(ctx context.Context, key string) error {
	_, err := c.client.Object.Delete(ctx, key)
	return err
}

// GetFileURL gets the full URL for a key
func (c *Client) GetFileURL(key string) string {
	if c.domain != "" {
		// Remove trailing slash from domain and leading slash from key to avoid double slashes
		domain := strings.TrimRight(c.domain, "/")
		key = strings.TrimLeft(key, "/")
		return fmt.Sprintf("%s/%s", domain, key)
	}
	return c.client.Object.GetObjectURL(key).String()
}
