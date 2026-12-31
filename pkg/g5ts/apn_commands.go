package g5ts

// GetAutoApnListCommand requests the APN profiles provisioned for the SIM.
type GetAutoApnListCommand struct{}

func (c *GetAutoApnListCommand) Module() string      { return "zwrt_apn_object" }
func (c *GetAutoApnListCommand) Method() string      { return "getAutoApnList" }
func (c *GetAutoApnListCommand) Authenticated() bool { return true }

// GetApnAtCidCommand requests the APN attached to a PDP context.
type GetApnAtCidCommand struct {
	CID int32 `json:"cid"`
}

// NewGetApnAtCidCommand targets the default PDP context (CID 1), like the web UI.
func NewGetApnAtCidCommand() *GetApnAtCidCommand {
	return &GetApnAtCidCommand{CID: 1}
}

func (c *GetApnAtCidCommand) Module() string      { return "zwrt_apn_object" }
func (c *GetApnAtCidCommand) Method() string      { return "getApnAtCid" }
func (c *GetApnAtCidCommand) Authenticated() bool { return true }

// EditManuApnCommand modifies a profile using the numeric enums expected by the firmware.
type EditManuApnCommand struct {
	ProfileName string `json:"profilename"`
	PDPType     int32  `json:"pdpType"`
	APN         string `json:"wanapn"`
	PPPAuthMode int32  `json:"pppAuthMode"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	ProfileID   string `json:"profileId"`
}

func (c *EditManuApnCommand) Module() string      { return "zwrt_apn_object" }
func (c *EditManuApnCommand) Method() string      { return "modifyManuApn" }
func (c *EditManuApnCommand) Authenticated() bool { return true }

// AddManuApnCommand creates a manual profile. Password must be AES-GCM encrypted.
type AddManuApnCommand struct {
	ProfileName string `json:"profilename"`
	PDPType     int32  `json:"pdpType"`
	APN         string `json:"wanapn"`
	PPPAuthMode int32  `json:"pppAuthMode"`
	Username    string `json:"username"`
	Password    string `json:"password"`
}

func (c *AddManuApnCommand) Module() string      { return "zwrt_apn_object" }
func (c *AddManuApnCommand) Method() string      { return "addManuApn" }
func (c *AddManuApnCommand) Authenticated() bool { return true }

// DeleteManuApnCommand deletes a manual profile by firmware profile ID.
type DeleteManuApnCommand struct {
	ProfileID string `json:"profileId"`
}

func (c *DeleteManuApnCommand) Module() string      { return "zwrt_apn_object" }
func (c *DeleteManuApnCommand) Method() string      { return "delete_manu_apn" }
func (c *DeleteManuApnCommand) Authenticated() bool { return true }
