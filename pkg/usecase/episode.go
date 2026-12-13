package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/errcode"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/external"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/repository"
	"github.com/aws/aws-xray-sdk-go/xray"
	"golang.org/x/sync/errgroup"
)

type ListEpisodesRequest struct {
	Limit    int
	Offset   int
	SeasonID string
	SeriesID string
}

type ListEpisodesResponse struct {
	Episodes entity.Episodes
	Series   entity.SeriesMulti
	Seasons  entity.Seasons
}

func (u *UsecaseImpl) ListEpisodes(ctx context.Context, req *ListEpisodesRequest) (*ListEpisodesResponse, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "usecase.UsecaseImpl#ListEpisodes")
	defer seg.Close(nil)

	key := fmt.Sprintf("%v", req)
	resp := &ListEpisodesResponse{}
	hit, err := u.valkey.Get(ctx, key, resp)
	if err != nil {
		return nil, errcode.New(err)
	}
	if hit {
		return resp, nil
	}

	params := &repository.ListEpisodesParams{
		Limit:    req.Limit,
		Offset:   req.Offset,
		SeasonID: req.SeasonID,
	}
	episodes, err := u.db.Episode.List(ctx, params)
	if err != nil {
		return nil, errcode.New(err)
	}

	series := make(entity.SeriesMulti, 0, len(episodes))
	series, err = u.db.Series.BatchGet(ctx, episodes.IDs())
	if err != nil {
		return nil, errcode.New(err)
	}

	seasons := make(entity.Seasons, 0, len(episodes))
	seasons, err = u.db.Season.BatchGet(ctx, episodes.IDs())
	if err != nil {
		return nil, errcode.New(err)
	}

	episodeIDs := episodes.IDs()
	ads := make([]external.Ad, len(episodeIDs))
	views := make([]external.View, len(episodeIDs))
	recs := make([]external.Recommendation, len(episodeIDs))

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		ads, err = u.external.ListAds(ctx, episodeIDs)
		if err != nil {
			return err
		}
		return nil
	})
	g.Go(func() error {
		views, err = u.external.ListViews(ctx, episodeIDs)
		if err != nil {
			return err
		}
		return nil
	})
	g.Go(func() error {
		recs, err = u.external.ListRecommendations(ctx, episodeIDs)
		if err != nil {
			return err
		}
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	external.MergeIntoEpisodes(episodes, ads, views, recs)

	go u.external.SendViewEvents(ctx, episodeIDs)

	resp = &ListEpisodesResponse{
		Episodes: episodes,
		Series:   series,
		Seasons:  seasons,
	}
	sanitizeListEpisodes(resp)

	u.valkey.Set(ctx, key, resp, time.Second*100)
	return resp, nil
}
