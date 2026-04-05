package config

const (
	ProjectID  = "ferme-assane-aida"
	Location   = "us-east4"
	ServiceID  = "fermeaidaassane"
	ConnectorID = "ferme"

	BaseURL = "https://firebasedataconnect.googleapis.com/v1beta/projects/" +
		ProjectID + "/locations/" + Location +
		"/services/" + ServiceID +
		"/connectors/" + ConnectorID
)
