package store

import (
	"context"
	"time"
)

type MetadataCandidate struct {
	ID            int64
	URL           string
	NeedThumbnail bool
	NeedDate      bool
}

func (s *Store) ListMetadataCandidates(ctx context.Context, thumbScore, feedScore float64, thumbLimit, dateLimit int) ([]MetadataCandidate, error) {
	days, err := s.FeedAgeLimit(ctx)
	if err != nil {
		return nil, err
	}
	// Give untried stories the first chance at both budgets. Within each
	// tier target the reader's feed order, not accumulated raw score alone.
	const priority = ` ORDER BY tried,feed_rank DESC,age_date DESC,id DESC LIMIT ?`
	rows, err := s.db.QueryContext(ctx, ageCTE+`, eligible AS (
 SELECT id,url,score,age_date,metadata_checked_at IS NOT NULL AS tried,`+freshnessRank+` AS feed_rank,
 COALESCE(thumbnail_url,'')='' AS missing_image,(`+validPublication+`) IS NOT TRUE AS missing_date
 FROM aged WHERE status='unread' AND archived_at IS NULL AND (?=0 OR age_date>=julianday('now')-?)
 AND (metadata_checked_at IS NULL OR julianday(metadata_checked_at)<julianday('now','-1 day'))
), candidates AS (
 SELECT id FROM (SELECT id FROM eligible WHERE score>=? AND missing_image`+priority+`)
 UNION SELECT id FROM (SELECT id FROM eligible WHERE score>=? AND missing_date`+priority+`)
) SELECT e.id,e.url,e.missing_image,e.missing_date
 FROM eligible e JOIN candidates c ON c.id=e.id ORDER BY e.tried,e.feed_rank DESC,e.age_date DESC,e.id DESC`,
		s.decayDays, s.decayDays, days, days, thumbScore, thumbLimit, feedScore, dateLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MetadataCandidate{}
	for rows.Next() {
		var c MetadataCandidate
		if err := rows.Scan(&c.ID, &c.URL, &c.NeedThumbnail, &c.NeedDate); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) RecordMetadata(ctx context.Context, id int64, thumb string, published time.Time) (bool, bool, error) {
	if published.Year() < 2000 || published.After(time.Now().Add(24*time.Hour)) {
		published = time.Time{}
	}
	var imageFilled, dateFilled bool
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, false, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(thumbnail_url,'')='' AND ?<>'',(`+validPublication+`) IS NOT TRUE AND ? IS NOT NULL FROM articles WHERE id=?`, thumb, dbTimestamp(published), id).Scan(&imageFilled, &dateFilled)
	if err != nil {
		return false, false, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE articles SET
 thumbnail_url=CASE WHEN COALESCE(thumbnail_url,'')='' AND ?<>'' THEN ? ELSE thumbnail_url END,
 published_at=CASE WHEN ? THEN ? ELSE published_at END,metadata_checked_at=CURRENT_TIMESTAMP WHERE id=?`, thumb, thumb, dateFilled, dbTimestamp(published), id)
	if err != nil {
		return false, false, err
	}
	if dateFilled {
		if err := indexStoredEvent(ctx, tx, id); err != nil {
			return false, false, err
		}
	}
	return imageFilled, dateFilled, tx.Commit()
}
