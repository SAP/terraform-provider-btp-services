package credstoremodels

// CmkEncryption is included in every credential read response.
type CmkEncryption struct {
	Status string `json:"status"`
}

// PasswordCredential is the API read response for a password credential.
type PasswordCredential struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	ModifiedAt    string        `json:"modifiedAt"`
	Status        string        `json:"status"`
	Unmodifiable  bool          `json:"unmodifiable"`
	Username      string        `json:"username"`
	Value         string        `json:"value"`
	CmkEncryption CmkEncryption `json:"cmkEncryption"`
	Type          string        `json:"type"`
}

// KeyCredential is the API read response for a key credential.
type KeyCredential struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	ModifiedAt    string        `json:"modifiedAt"`
	Status        string        `json:"status"`
	Unmodifiable  bool          `json:"unmodifiable"`
	Value         string        `json:"value"`
	CmkEncryption CmkEncryption `json:"cmkEncryption"`
	Type          string        `json:"type"`
}

// KeyringRotation is the rotation sub-object in a keyring credential response.
type KeyringRotation struct {
	Period         int    `json:"period"`
	LastRotateDate string `json:"lastRotateDate,omitempty"`
}

// KeyringCredential is the API read response for a keyring credential.
type KeyringCredential struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	ModifiedAt      string          `json:"modifiedAt"`
	Status          string          `json:"status"`
	Unmodifiable    bool            `json:"unmodifiable"`
	Exportable      bool            `json:"exportable"`
	Enclosed        bool            `json:"enclosed"`
	Length          int             `json:"length"`
	ActiveVersionID int             `json:"activeVersionId"`
	Rotation        KeyringRotation `json:"rotation"`
	CmkEncryption   CmkEncryption   `json:"cmkEncryption"`
	Type            string          `json:"type"`
}

// CredentialListItem is a single entry in a list response (API only returns name).
type CredentialListItem struct {
	Name string `json:"name"`
}

// CredentialListSort is the sort sub-object returned in list responses.
type CredentialListSort struct {
	Sorted   bool `json:"sorted"`
	Unsorted bool `json:"unsorted"`
	Empty    bool `json:"empty"`
}

// CredentialListResponse is the envelope returned by GET /passwords, /keys, /keyrings.
type CredentialListResponse struct {
	Content          []CredentialListItem `json:"content"`
	TotalElements    int                  `json:"totalElements"`
	TotalPages       int                  `json:"totalPages"`
	First            bool                 `json:"first"`
	Last             bool                 `json:"last"`
	NumberOfElements int                  `json:"numberOfElements"`
	Number           int                  `json:"number"`
	Size             int                  `json:"size"`
	Empty            bool                 `json:"empty"`
	Sort             CredentialListSort   `json:"sort"`
}

// CreatePasswordRequest is the body sent to POST /credentials/password.
type CreatePasswordRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Value    string `json:"value"`
	Status   string `json:"status,omitempty"`
}

// CreateKeyRequest is the body sent to POST /credentials/key.
type CreateKeyRequest struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Status string `json:"status,omitempty"`
}

// KeyringRotationRequest is the rotation sub-object for keyring create/update.
type KeyringRotationRequest struct {
	Period int `json:"period"`
}

// CreateKeyringRequest is the body sent to POST /credentials/keyring.
type CreateKeyringRequest struct {
	Name       string                  `json:"name"`
	Status     string                  `json:"status,omitempty"`
	Length     int                     `json:"length,omitempty"`
	Exportable bool                    `json:"exportable,omitempty"`
	Rotation   *KeyringRotationRequest `json:"rotation,omitempty"`
}
