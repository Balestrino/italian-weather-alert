package documents

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"mime"
	"net/url"
	"regexp"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var errObjectMissing = errors.New("retained object missing")
var hashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type S3 struct {
	client   *minio.Client
	bucket   string
	compress bool
}

func NewS3(endpoint, bucket, accessKey, secretKey string) (*S3, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" || (u.Path != "" && u.Path != "/") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") || bucket == "" || accessKey == "" || secretKey == "" {
		return nil, ErrInvalid
	}
	c, err := minio.New(u.Host, &minio.Options{Creds: credentials.NewStaticV4(accessKey, secretKey, ""), Secure: u.Scheme == "https", Region: "us-east-1", BucketLookup: minio.BucketLookupPath})
	if err != nil {
		return nil, ErrStorage
	}
	return &S3{client: c, bucket: bucket}, nil
}

// Initialize is explicit; no request or normal service startup creates buckets
// or changes bucket policy. Newly created buckets have no public policy.
func (s *S3) Initialize(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return ErrStorage
	}
	if exists {
		return nil
	}
	if err = s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{Region: "us-east-1"}); err != nil {
		if exists, e := s.client.BucketExists(ctx, s.bucket); e != nil || !exists {
			return ErrStorage
		}
	}
	return nil
}

func (s *S3) Read(ctx context.Context, hash string, size int64) ([]byte, error) {
	b, _, _, err := s.read(ctx, hash, size)
	return b, err
}

const gzipFormat = "gzip-v1"
const formatHeader = "X-Amz-Meta-Iwa-Format"

// WithCompression configures new writes only. All readers handle mixed buckets.
func (s *S3) WithCompression(enabled bool) *S3 {
	copy := *s
	copy.compress = enabled
	return &copy
}

func (s *S3) read(ctx context.Context, hash string, size int64) ([]byte, string, int64, error) {
	if !hashPattern.MatchString(hash) || size < 0 || size > MaxAcquisitionBytes {
		return nil, "", 0, ErrInvalid
	}
	// Get the metadata and the body from one GET, even during a replacement.
	obj, info, headers, err := (minio.Core{Client: s.client}).GetObject(ctx, s.bucket, objectKey(hash), minio.GetObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, "", 0, errObjectMissing
		}
		return nil, "", 0, ErrStorage
	}
	defer obj.Close()
	format := headers.Get(formatHeader)
	if values := headers.Values(formatHeader); len(values) > 1 || len(values) == 1 && format == "" {
		return nil, "", 0, ErrStorage
	}
	raw, err := decodeOriginal(obj, format, hash, size)
	return raw, format, info.Size, err
}

func decodeOriginal(src io.Reader, format, hash string, size int64) ([]byte, error) {
	if size < 0 || size > MaxAcquisitionBytes || format != "" && format != gzipFormat {
		return nil, ErrStorage
	}
	body, err := io.ReadAll(io.LimitReader(src, size+1))
	if err != nil || int64(len(body)) > size {
		return nil, ErrStorage
	}
	if format == gzipFormat {
		compressed := bytes.NewReader(body)
		z, err := gzip.NewReader(compressed)
		if err != nil {
			return nil, ErrStorage
		}
		z.Multistream(false)
		body, err = io.ReadAll(io.LimitReader(z, size+1))
		if z.Close() != nil || err != nil || compressed.Len() != 0 {
			return nil, ErrStorage
		}
	}
	if int64(len(body)) != size || digest(body) != hash {
		return nil, ErrStorage
	}
	return body, nil
}

func compressible(media string) bool {
	mt, _, err := mime.ParseMediaType(media)
	return err == nil && (mt == "text/html" || mt == "application/json" || strings.HasSuffix(mt, "+json"))
}

func encodeOriginal(b []byte, level int) ([]byte, string, error) {
	if level == 0 {
		return b, "", nil
	}
	var buf bytes.Buffer
	z, err := gzip.NewWriterLevel(&buf, level)
	if err != nil {
		return nil, "", err
	}
	_, err = z.Write(b)
	if z.Close() != nil || err != nil {
		return nil, "", ErrStorage
	}
	if buf.Len() >= len(b) {
		return b, "", nil
	}
	return buf.Bytes(), gzipFormat, nil
}

func (s *S3) Ensure(ctx context.Context, hash string, b []byte) error {
	return s.EnsureResource(ctx, hash, b, "")
}

func (s *S3) EnsureResource(ctx context.Context, hash string, b []byte, media string) error {
	if !hashPattern.MatchString(hash) || digest(b) != hash || len(b) > MaxAcquisitionBytes {
		return ErrInvalid
	}
	_, err := s.Read(ctx, hash, int64(len(b)))
	if !errors.Is(err, errObjectMissing) {
		return err
	}
	level := 0
	if s.compress && compressible(media) {
		level = 6
	}
	body, format, err := encodeOriginal(b, level)
	if err != nil {
		return err
	}
	return s.replace(ctx, hash, int64(len(b)), body, format)
}

func (s *S3) replace(ctx context.Context, hash string, size int64, body []byte, format string) error {
	opts := minio.PutObjectOptions{ContentType: "application/octet-stream", DisableMultipart: true, SendContentMd5: true}
	if format != "" {
		opts.UserMetadata = map[string]string{"Iwa-Format": format}
	}
	if _, err := s.client.PutObject(ctx, s.bucket, objectKey(hash), bytes.NewReader(body), int64(len(body)), opts); err != nil {
		return ErrStorage
	}
	_, actual, _, err := s.read(ctx, hash, size)
	if err != nil || actual != format {
		return ErrStorage
	}
	return nil
}

// Delete is idempotent. PostgreSQL removes all references and durably queues
// the hash before this object-store effect is attempted.
func (s *S3) Delete(ctx context.Context, hash string) error {
	if !hashPattern.MatchString(hash) {
		return ErrInvalid
	}
	if err := s.client.RemoveObject(ctx, s.bucket, objectKey(hash), minio.RemoveObjectOptions{}); err != nil {
		return ErrStorage
	}
	return nil
}
