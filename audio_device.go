//go:build sound && cgo

package main

import "github.com/gen2brain/malgo"

func newOutput() *output { return newWorker(openDevice) }

func openDevice(e *effect) (func(), error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, err
	}
	release := func() { _ = ctx.Uninit(); ctx.Free() }
	cfg := malgo.DefaultDeviceConfig(malgo.Playback)
	cfg.Playback.Channels = 1
	cfg.Playback.Format = malgo.FormatS16
	cfg.SampleRate = sampleRate
	cfg.PeriodSizeInMilliseconds = 10
	dev, err := malgo.InitDevice(ctx.Context, cfg, malgo.DeviceCallbacks{
		Data: func(out, _ []byte, _ uint32) { e.render(out) },
	})
	if err != nil {
		release()
		return nil, err
	}
	closeDevice := func() { dev.Uninit(); release() }
	if err = dev.Start(); err != nil {
		closeDevice()
		return nil, err
	}
	return closeDevice, nil
}
