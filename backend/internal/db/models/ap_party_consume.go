package models

import "encoding/json"

func (m *ApPartyConsume) GetSplitParticipantIds() []int64 {
	var ids []int64
	if m.SplitParticipantIds != nil {
		json.Unmarshal([]byte(*m.SplitParticipantIds), &ids)
	}
	return ids
}

func (m *ApPartyConsume) SetSplitParticipantIds(ids []int64) {
	if len(ids) == 0 {
		m.SplitParticipantIds = nil
		return
	}
	data, _ := json.Marshal(ids)
	dataStr := string(data)
	m.SplitParticipantIds = &dataStr
}
