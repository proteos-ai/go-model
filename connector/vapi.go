package connectormodel

// ConnectorKeyVapi is the pre-built connector that stores the private API key
// of an organization's own Vapi account, which its phone agents then run on
// instead of the platform's.
const ConnectorKeyVapi = "vapi"

// VapiSettingRegion is the connection setting that names the Vapi region the
// account lives in. Accounts, keys and SIP hosts never cross regions.
const VapiSettingRegion = "region"

// VapiMethodListVoices is the connector method that lists the voices of one
// voice provider.
const VapiMethodListVoices = "list_voices"

const (
	VapiRegionUs = "us"
	VapiRegionEu = "eu"
)

// VapiApiBaseUrl is the API host of the region a connection's settings name.
// Settings without a region mean the US, which every Vapi plan can use; the EU
// needs Vapi's Premier package. isKnown is false for any other value: a call
// must not reach another region than the one that was asked for.
func VapiApiBaseUrl(settings map[string]any) (baseUrl string, isKnown bool) {
	region, isSet := settings[VapiSettingRegion]
	if !isSet {
		region = VapiRegionUs
	}
	switch region {
	case VapiRegionUs:
		return "https://api.vapi.ai", true
	case VapiRegionEu:
		return "https://api.eu.vapi.ai", true
	default:
		return "", false
	}
}
