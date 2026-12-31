package g5ts

// Parental-control requests for zwrt_router.api.

type RouterGetPctrlByMACCommand struct {
	SrcMAC string `json:"src_mac"`
}

func (*RouterGetPctrlByMACCommand) Module() string      { return "zwrt_router.api" }
func (*RouterGetPctrlByMACCommand) Method() string      { return "router_get_pctrl_by_mac" }
func (*RouterGetPctrlByMACCommand) Authenticated() bool { return true }

type PctrlAction string

const (
	PctrlActionAdd    PctrlAction = "add"
	PctrlActionModify PctrlAction = "modify"
	PctrlActionDelete PctrlAction = "delete"
)

type RouterSetPctrlCommand struct {
	Action    PctrlAction `json:"action"`
	SrcMAC    string      `json:"src_mac,omitempty"`
	Weekdays  string      `json:"weekdays,omitempty"`
	StartTime string      `json:"start_time,omitempty"`
	StopTime  string      `json:"stop_time,omitempty"`
	Enabled   *bool       `json:"enabled,omitempty" g5ts:"boolint"`
	SectionID []string    `json:"section_id,omitempty"`
}

func (*RouterSetPctrlCommand) Module() string                { return "zwrt_router.api" }
func (*RouterSetPctrlCommand) Method() string                { return "router_set_pctrl" }
func (*RouterSetPctrlCommand) Authenticated() bool           { return true }
func (c RouterSetPctrlCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type RouterDeletePctrlByMACCommand struct {
	SrcMAC string `json:"src_mac"`
}

func (*RouterDeletePctrlByMACCommand) Module() string      { return "zwrt_router.api" }
func (*RouterDeletePctrlByMACCommand) Method() string      { return "router_delete_pctrl_by_mac" }
func (*RouterDeletePctrlByMACCommand) Authenticated() bool { return true }

type RouterGetMACsSettedPctrlCommand struct{}

func (*RouterGetMACsSettedPctrlCommand) Module() string      { return "zwrt_router.api" }
func (*RouterGetMACsSettedPctrlCommand) Method() string      { return "router_get_macs_setted_pctrl" }
func (*RouterGetMACsSettedPctrlCommand) Authenticated() bool { return true }
