package value_object

type ClientType string

const (
	ClientTypeWeb       ClientType = "WEB"
	ClientTypeMobile    ClientType = "MOBILE"
	ClientTypeDesktop   ClientType = "DESKTOP"
	ClientTypeIoTDevice ClientType = "IOT_DEVICE"
)

func (c ClientType) IsValid() bool {
	switch c {
	case ClientTypeWeb, ClientTypeMobile, ClientTypeDesktop, ClientTypeIoTDevice:
		return true
	default:
		return false
	}
}
