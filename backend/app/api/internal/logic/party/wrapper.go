package party

import (
	"apartner/app/api/internal/logic/user"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"encoding/json"
)

func WrapParty(party *models.ApParty, owner *models.ApUser) *types.Party {

	images := party.GetImages()

	p := &types.Party{
		Id:              party.ID,
		OwnerId:         party.OwnerID,
		Name:            party.Name,
		Description:     party.Description,
		Banner:          party.Banner,
		StartTime:       party.StartTime.Unix(),
		EndTime:         party.EndTime.Unix(),
		Notification:    party.Notification,
		OpenRecruitment: party.OpenRecruitment > 0,
		Images:          images,
	}

	if owner != nil {
		p.Owner = user.WrapUser(owner)
	}

	return p
}

func WrapPartyParticipant(participant *models.ApPartyParticipant, u *models.ApUser) (res *types.PartyParticipant) {
	res = &types.PartyParticipant{
		Id:      participant.ID,
		PartyId: participant.PartyID,
		Name:    participant.Name,
		Avatar:  participant.Avatar,
		UserId:  participant.UserID,
	}

	if u != nil {
		res.User = user.WrapUser(u)
	}

	return
}

func WrapPartyConsume(consumes *models.ApPartyConsume) (res *types.PartyConsume) {
	splitParticipantIds := make([]int64, 0)
	if consumes.SplitParticipantIds != nil {
		json.Unmarshal([]byte(*consumes.SplitParticipantIds), &splitParticipantIds)
	}
	res = &types.PartyConsume{
		Id:                  consumes.ID,
		PartyId:             consumes.PartyID,
		ParticipantId:       consumes.ParticipantID,
		Title:               consumes.Title,
		ConsumeType:         consumes.ConsumeType,
		Amount:              consumes.Amount,
		SplitParticipantIds: splitParticipantIds,
		Remark:              consumes.Remark,
	}
	return
}
