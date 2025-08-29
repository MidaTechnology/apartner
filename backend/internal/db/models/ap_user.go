package models

import "encoding/json"

func (m *ApUser) GetLabels() []string {
	var labels []string
	if m.Labels != nil {
		json.Unmarshal([]byte(*m.Labels), &labels)
	}
	return labels
}

func (m *ApUser) SetLabels(labels []string) {
	ls, _ := json.Marshal(labels)
	lsStr := string(ls)
	m.Labels = &lsStr
}
