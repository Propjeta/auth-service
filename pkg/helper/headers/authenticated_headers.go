package headers

import (
	"context"
	"errors"

	"google.golang.org/grpc/metadata"
)

// AuthHeaders : Header metadata struct.
type AuthHeaders struct {
	Auth      string `mod:"trim" validate:"required"`
	Lang      string `mod:"trim" validate:"required,bcp47_language_tag"`
	Agent     string `mod:"trim" validate:"required,min=10,max=1000"`
	Device    string `mod:"trim" validate:"required,min=10,max=1000"`
	IPAddress string `mod:"trim" validate:"required,hostname_port"`
}

func GetAuthHeader(ctx context.Context) (AuthHeaders, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return AuthHeaders{}, errors.New("missing metadata")
	}

	get := func(key string) (string, error) {
		values := md.Get(key)
		if len(values) == 0 {
			return "", errors.New("missing " + key)
		}
		return values[0], nil
	}

	auth, err := get("authentication_header")
	if err != nil {
		return AuthHeaders{}, err
	}
	lang, err := get("lang_header")
	if err != nil {
		return AuthHeaders{}, err
	}
	agent, err := get("agent_header")
	if err != nil {
		return AuthHeaders{}, err
	}
	device, err := get("device_header")
	if err != nil {
		return AuthHeaders{}, err
	}
	ip, err := get("ip_address_header")
	if err != nil {
		return AuthHeaders{}, err
	}

	return AuthHeaders{
		Auth:      auth,
		Lang:      lang,
		Agent:     agent,
		Device:    device,
		IPAddress: ip,
	}, nil
}
