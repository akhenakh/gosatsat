package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/akhenakh/maprender"
	. "go.hasen.dev/shirei"
)

// mapTileSize is the renderer's tile size. The base map and the overlay must
// agree on it or markers are drawn at the wrong distance from the center:
// maprender uses 512 px tiles, so a hardcoded 256 halved every offset.
const mapTileSize = maprender.TileSize

// mapRenderW/mapRenderH is the working resolution of the base map. It is wider
// than tall so the map fills a typical desktop window.
const (
	mapRenderW = 1440
	mapRenderH = 810
)

var (
	mapStyleMu     sync.Mutex
	cachedStyle    *maprender.MapStyle
	mapStyleErr    error
	mapStyleURL    = "https://tiles.openfreemap.org/styles/positron"
	mapRenderCalls atomic.Int64 // number of base-map renders (tests)
)

func worldMapStyle() (*maprender.MapStyle, error) {
	mapStyleMu.Lock()
	defer mapStyleMu.Unlock()
	if cachedStyle != nil || mapStyleErr != nil {
		return cachedStyle, mapStyleErr
	}
	st, err := maprender.FetchStyle(mapStyleURL)
	if err != nil {
		mapStyleErr = err
		return nil, err
	}
	cachedStyle = st
	return st, nil
}

func mercatorWorld(lat, lng float64, zoom int) (x, y float64) {
	world := float64(mapTileSize) * math.Pow(2, float64(zoom))
	lat = math.Max(-85.05112878, math.Min(85.05112878, lat))
	latRad := lat * math.Pi / 180
	x = (lng + 180) / 360 * world
	y = (1 - math.Log(math.Tan(latRad)+1/math.Cos(latRad))/math.Pi) / 2 * world
	return x, y
}

// projectToMap maps lat/lng to a pixel in a map image of w x h centered at
// centerLat/centerLng and rendered at the given zoom.
func projectToMap(lat, lng, centerLat, centerLng float64, zoom, w, h int) (float64, float64) {
	gx, gy := mercatorWorld(lat, lng, zoom)
	cx, cy := mercatorWorld(centerLat, centerLng, zoom)
	return gx - cx + float64(w)/2, gy - cy + float64(h)/2
}

// renderWorldMap renders the base map (no markers) using maprender.
func renderWorldMap(ctx context.Context, centerLat, centerLng float64, zoom, w, h int) (*image.RGBA, error) {
	mapRenderCalls.Add(1)
	style, err := worldMapStyle()
	if err != nil {
		return nil, err
	}
	req := maprender.RenderRequest{
		CenterLat:        centerLat,
		CenterLng:        centerLng,
		Zoom:             zoom,
		Width:            w,
		Height:           h,
		DevicePixelRatio: 1,
		Style:            style,
	}
	return maprender.Render(ctx, req)
}

// simpleWorldFallback draws a graticule-only world map when tile rendering is
// unavailable, so the map tab still conveys satellite positions.
func simpleWorldFallback(centerLat, centerLng float64, zoom, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{22, 34, 48, 255}), image.Point{}, draw.Src)

	grid := color.RGBA{44, 66, 88, 255}
	for lng := -180; lng <= 180; lng += 30 {
		x, _ := projectToMap(0, float64(lng), centerLat, centerLng, zoom, w, h)
		drawMapLine(img, x, 0, x, float64(h), grid)
	}
	for lat := -80; lat <= 80; lat += 20 {
		_, y := projectToMap(float64(lat), 0, centerLat, centerLng, zoom, w, h)
		drawMapLine(img, 0, y, float64(w), y, grid)
	}
	return img
}

func drawMapLine(img *image.RGBA, x0, y0, x1, y1 float64, c color.RGBA) {
	dx, dy := x1-x0, y1-y0
	steps := int(math.Hypot(dx, dy))
	if steps <= 0 {
		img.SetRGBA(int(x0), int(y0), c)
		return
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		img.SetRGBA(int(x0+dx*t+0.5), int(y0+dy*t+0.5), c)
	}
}

// requestMapRender starts a background base-map render if one is not running.
// The base is what is expensive (tiles, fonts, labels); satellite positions
// are drawn as an overlay by the view and never trigger this.
func (s *State) requestMapRender() {
	if s.mapRendering {
		return
	}
	s.mapRendering = true
	s.mapErr = ""

	centerLat := s.mapCenterLat
	centerLng := s.mapCenterLng
	zoom := s.mapZoom

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()

		img, err := renderWorldMap(ctx, centerLat, centerLng, zoom, mapRenderW, mapRenderH)
		if err != nil {
			img = simpleWorldFallback(centerLat, centerLng, zoom, mapRenderW, mapRenderH)
		}
		WithFrameLock(func() {
			s.mapBase = img
			s.mapBaseKey = mapKey(centerLat, centerLng, zoom)
			s.mapBaseCenterLat = centerLat
			s.mapBaseCenterLng = centerLng
			s.mapBaseZoom = zoom
			s.mapRendering = false
			if err != nil {
				s.mapErr = fmt.Sprintf("map tiles unavailable (%v); showing simple grid", err)
			}
		})
		RequestNextFrame()
	}()
}

func mapKey(lat, lng float64, zoom int) string {
	return fmt.Sprintf("%.3f/%.3f/%d", lat, lng, zoom)
}

// prepareDemoMap renders the base map synchronously for `--demo --tab map`
// snapshots, falling back to the graticule when tiles are unreachable.
func prepareDemoMap() {
	lat, lng, zoom := st.mapCenterLat, st.mapCenterLng, st.mapZoom
	if st.cfg.Location != nil {
		lat, lng = st.cfg.Location.Lat, st.cfg.Location.Lng
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	base, err := renderWorldMap(ctx, lat, lng, zoom, mapRenderW, mapRenderH)
	if err != nil {
		base = simpleWorldFallback(lat, lng, zoom, mapRenderW, mapRenderH)
	}
	st.mapCenterLat, st.mapCenterLng, st.mapInit = lat, lng, true
	st.mapBase = base
	st.mapBaseKey = mapKey(lat, lng, zoom)
	st.mapBaseCenterLat, st.mapBaseCenterLng, st.mapBaseZoom = lat, lng, zoom
}
