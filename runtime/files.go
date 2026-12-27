package runtime

import (
	"context"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/abema/go-mp4"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"time"
)

func measure(f *os.File, m Object, kind string, n int64) error {
	if n <= 0 || n > core.MaxFile {
		return core.ErrOutput
	}
	if _, e := f.Seek(0, 0); e != nil {
		return e
	}
	switch kind {
	case "image/png":
		cfg, e := png.DecodeConfig(f)
		if e != nil || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 12000000 {
			return core.ErrOutput
		}
		if _, e = f.Seek(0, 0); e != nil {
			return e
		}
		if _, e = png.Decode(f); e != nil {
			return core.ErrOutput
		}
		m["width_pixels"] = cfg.Width
		m["height_pixels"] = cfg.Height
	case "video/mp4":
		info, e := mp4.Probe(f)
		if e != nil {
			return core.ErrOutput
		}
		for _, track := range info.Tracks {
			if track.Encrypted || track.Timescale == 0 {
				return core.ErrOutput
			}
			if track.Codec == mp4.CodecMP4A {
				continue
			}
			if track.Codec != mp4.CodecAVC1 || track.AVC == nil || m["duration_seconds"] != nil {
				return core.ErrOutput
			}
			var ticks uint64
			idx := 0
			for _, chunk := range track.Chunks {
				end := chunk.DataOffset
				for range chunk.SamplesPerChunk {
					if idx >= len(track.Samples) || end >= uint64(n) {
						return core.ErrOutput
					}
					sm := track.Samples[idx]
					idx++
					end += uint64(sm.Size)
					ticks += uint64(sm.TimeDelta)
					if end > uint64(n) || sm.Size == 0 {
						return core.ErrOutput
					}
				}
			}
			if ticks == 0 || idx != len(track.Samples) || ticks > 3600*uint64(track.Timescale) {
				return core.ErrOutput
			}
			m["duration_seconds"] = float64((ticks*1000000+uint64(track.Timescale)/2)/uint64(track.Timescale)) / 1000000
		}
		if m["duration_seconds"] == nil {
			return core.ErrOutput
		}
	default:
		return core.ErrOutput
	}
	return nil
}
func (s *Server) stage(ctx context.Context, t task, pos int, r io.Reader) error {
	id := uid("asset_")
	path := filepath.Join(s.Root, id)
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	keep := false
	defer func() {
		f.Close()
		if !keep {
			os.Remove(path)
		}
	}()
	n, e := io.Copy(f, io.LimitReader(r, core.MaxFile+1))
	if e != nil {
		return e
	}
	p := t.job.Profile
	now := time.Now().UTC()
	expires := now.Add(s.TTL)
	m := Object{"id": id, "object": "asset", "size_bytes": n, "mime_type": p.MIME, "type": core.Kind(p.Operation), "created_at": stamp(now), "expires_at": stamp(expires)}
	if e = measure(f, m, p.MIME, n); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	dir, e := os.Open(s.Root)
	if e != nil {
		return e
	}
	e = dir.Sync()
	dir.Close()
	if e != nil {
		return e
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var valid bool
	if e = tx.QueryRowContext(ctx, "SELECT epoch=$1 AND phase<>'done' AND deadline>clock_timestamp() FROM mg_task WHERE id=$2 FOR UPDATE", t.epoch, t.g.ID).Scan(&valid); e != nil || !valid {
		return core.ErrOutput
	}
	res, e := tx.ExecContext(ctx, "INSERT INTO mg_file(id,tenant,gen,pos,meta,expires) VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT(gen,pos) DO NOTHING", id, t.tenant, t.g.ID, pos, m, expires)
	if e != nil {
		return e
	}
	count, e := res.RowsAffected()
	if e != nil {
		return e
	}
	keep = count == 1
	return tx.Commit()
}
