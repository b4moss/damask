package api

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"damask/server/internal/service"

	"github.com/gofiber/fiber/v3"
)

// resolveBulkAssetIDs returns either the explicit asset ID list or every ID
// matching the provided library filter. When match is set, assetIDs must be empty.
func (s *Server) resolveBulkAssetIDs(
	c fiber.Ctx,
	workspaceID string,
	assetIDs []string,
	match *AssetMatchFilter,
) ([]string, error) {
	if match == nil {
		return assetIDs, nil
	}
	ids, err := s.listMatchingAssetIDs(c.Context(), workspaceID, match)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "project_id is required") {
			return nil, errRes(c, fiber.StatusBadRequest, msg)
		}
		if strings.Contains(msg, "not an image") {
			return nil, errRes(c, fiber.StatusUnprocessableEntity, msg)
		}
		return nil, ErrorStatusResponse(c, err)
	}
	if len(ids) == 0 {
		return nil, errRes(c, fiber.StatusUnprocessableEntity, "no assets match the given filter")
	}
	return ids, nil
}

func (s *Server) listMatchingAssetIDs(
	ctx context.Context,
	workspaceID string,
	match *AssetMatchFilter,
) ([]string, error) {
	if len(match.Fields) > 0 {
		filters := make([]service.FieldFilter, 0, len(match.Fields))
		for _, f := range match.Fields {
			key := strings.TrimSpace(f.Key)
			op := strings.TrimSpace(f.Operator)
			if op == "" {
				op = "eq"
			}
			if key == "" {
				continue
			}
			filters = append(filters, service.FieldFilter{
				Key:      key,
				Operator: op,
				Value:    f.Value,
			})
		}
		if len(filters) == 0 {
			return nil, fmt.Errorf("match.fields: %w", errors.New("no valid field filters"))
		}
		return s.assets.ListMatchingIDsByFields(ctx, service.ListAssetsByFieldsParams{
			WorkspaceID:  workspaceID,
			FieldFilters: filters,
		})
	}

	lp, err := s.matchFilterToListParams(ctx, workspaceID, match)
	if err != nil {
		return nil, err
	}
	return s.assets.ListMatchingIDs(ctx, lp)
}

func (s *Server) matchFilterToListParams(
	ctx context.Context,
	workspaceID string,
	match *AssetMatchFilter,
) (service.ListAssetsParams, error) {
	lp := service.ListAssetsParams{WorkspaceID: workspaceID}
	if match == nil {
		return lp, nil
	}

	if q := strings.TrimSpace(match.Q); q != "" {
		lp.SearchQuery = q
	}
	for _, t := range match.Tags {
		name := strings.TrimSpace(strings.ToLower(t))
		if name != "" {
			lp.TagNames = append(lp.TagNames, name)
		}
	}

	var folderParam, projectParam string
	if match.FolderID != nil {
		folderParam = *match.FolderID
	}
	if match.ProjectID != nil {
		projectParam = *match.ProjectID
	}
	folderID, projectID, isRoot, err := parseFolderFilter(folderParam, projectParam)
	if err != nil {
		return lp, err
	}
	lp.FolderID = folderID
	lp.ProjectID = projectID
	lp.FolderIsRoot = isRoot

	if match.CollectionID != nil && strings.TrimSpace(*match.CollectionID) != "" {
		cid := strings.TrimSpace(*match.CollectionID)
		lp.CollectionID = &cid
	}
	if match.Mime != nil && strings.TrimSpace(*match.Mime) != "" {
		mime := strings.TrimSpace(*match.Mime)
		lp.MimePrefix = &mime
	}

	if match.SimilarTo != nil && strings.TrimSpace(*match.SimilarTo) != "" {
		similarTo := strings.TrimSpace(*match.SimilarTo)
		anchorID, err := s.applySimilarToIDs(ctx, workspaceID, similarTo, &lp)
		if err != nil {
			return lp, err
		}
		// Include the similarity anchor so match-all covers what the grid shows.
		if anchorID != "" {
			lp.SimilarToIDs = append([]string{anchorID}, lp.SimilarToIDs...)
		}
	}

	return lp, nil
}

// applySimilarToIDs sets lp.SimilarToIDs to visually similar asset IDs (excluding the
// anchor) and returns the anchor asset ID.
func (s *Server) applySimilarToIDs(
	ctx context.Context,
	workspaceID, similarTo string,
	lp *service.ListAssetsParams,
) (anchorID string, err error) {
	anchorDTO, err := s.assets.Get(ctx, workspaceID, similarTo)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(anchorDTO.MimeType, "image/") {
		return "", fmt.Errorf("similar_to asset is not an image")
	}
	if anchorDTO.CurrentVersionID == nil || s.visualSimilaritySvc == nil {
		lp.SimilarToIDs = []string{}
		return anchorDTO.ID, nil
	}
	similar, err := s.visualSimilaritySvc.FindSimilarEnriched(
		ctx,
		workspaceID,
		*anchorDTO.CurrentVersionID,
	)
	if err != nil {
		return "", err
	}
	seen := map[string]struct{}{anchorDTO.ID: {}}
	lp.SimilarToIDs = make([]string, 0, len(similar))
	for _, item := range similar {
		if _, ok := seen[item.AssetID]; ok {
			continue
		}
		seen[item.AssetID] = struct{}{}
		lp.SimilarToIDs = append(lp.SimilarToIDs, item.AssetID)
	}
	return anchorDTO.ID, nil
}
