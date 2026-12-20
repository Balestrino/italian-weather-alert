package config

import "errors"

// Storage secrets are loaded only for explicit storage operations. The public
// process reads them only when retained-copy access is explicitly enabled.
type Storage struct {
	Bucket, AccessKey, SecretKey string
	Compress                     bool
}

func LoadStorage() (Storage, error) {
	c := Storage{Bucket: env("IWA_RUSTFS_BUCKET", "iwa-originals")}
	switch env("IWA_COMPRESS_ORIGINALS", "false") {
	case "true":
		c.Compress = true
	case "false":
	default:
		return Storage{}, errors.New("invalid IWA_COMPRESS_ORIGINALS")
	}
	var err error
	c.AccessKey, err = secret("IWA_RUSTFS_ACCESS_KEY_FILE")
	if err != nil {
		return Storage{}, err
	}
	c.SecretKey, err = secret("IWA_RUSTFS_SECRET_KEY_FILE")
	if err != nil {
		return Storage{}, err
	}
	return c, nil
}
