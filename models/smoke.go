package models

import (
	"github.com/jdxyw/generativeart/common"
	"github.com/rexposadas/art/util"
	"github.com/rexposadas/art/util/config"
	"math/rand"
	"time"

	"github.com/jdxyw/generativeart"
	"github.com/jdxyw/generativeart/arts"
)

func Smoke(cfg config.Config) {
	rand.Seed(time.Now().Unix())

	// Override prefix for smoke command
	cfg.Out.Prefix = "smoke"

	c := generativeart.NewCanva(cfg.Canvas.Width, cfg.Canvas.Height)
	c.SetBackground(common.Black)
	c.SetLineWidth(1.0)
	c.SetLineColor(util.RnColor())
	c.SetAlpha(30)
	c.SetColorSchema(util.RnColorScheme())
	c.SetIterations(4)
	c.FillBackground()
	c.Draw(arts.NewSilkSmoke(400, 20, 0.2, 2, 10, 30, false))
	if err := c.ToPNG(cfg.OutURL()); err != nil {
		panic(err)
	}
}
