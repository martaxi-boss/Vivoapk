// MPEG-TS random-access-point splitter from Polyfin v0.100.1
// internal/hls/split.go. Copyright (c) 2026 moodiness and contributors;
// MIT, see third_party/polyfin/LICENSE. Adapted to bound each in-memory GOP
// and announce the next keyframe so a one-segment job can stop at its end.
package bridge

import (
 "bufio"
 "encoding/binary"
 "errors"
 "fmt"
 "io"
 "time"
)
type piece struct{
 data []byte
 init bool
 timescale uint64
 keyframe bool
 at,end time.Duration
 ends bool
}
func tsClockDuration(value,timescale uint64)time.Duration{
 seconds:=value/timescale;rest:=value%timescale
 return time.Duration(seconds)*time.Second+time.Duration(rest*uint64(time.Second)/timescale)
}
func cut(err error)error{
 if errors.Is(err,io.EOF)||errors.Is(err,io.ErrUnexpectedEOF){return io.ErrUnexpectedEOF}
 return err
}
const (
	tsPacket = 188
	// timestampOffset is added to the timestamps of the output (FFmpeg's
	// -output_ts_offset): the first video frames of a stream with B-frames
	// decode before zero, and neither format takes negative timestamps.
	timestampOffset = 10 * time.Second
)

// splitTS reads an MPEG-TS stream and cuts it before every video keyframe:
// a PES of a video stream starting in a packet flagged as a random access
// point. Each such piece begins with the last PAT and PMT seen, so that a
// segment decodes on its own.
func splitTS(r io.Reader, emit func(piece) error) error {
	in := bufio.NewReaderSize(r, 1<<16)
	var pat, pmt []byte
	var pmtPID uint16 = 0x1fff
	var current []byte
	var keyframe bool
	var at time.Duration
	packet := make([]byte, tsPacket)
	for {
		if _, err := io.ReadFull(in, packet); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("read a transport packet: %w", cut(err))
		}
		if packet[0] != 0x47 {
			return errors.New("the output lost transport stream sync")
		}
		pid := binary.BigEndian.Uint16(packet[1:]) & 0x1fff
		switch pid {
		case 0:
			pat = append(pat[:0], packet...)
			if found, ok := programMapPID(packet); ok {
				pmtPID = found
			}
		case pmtPID:
			pmt = append(pmt[:0], packet...)
		}
		if pts, ok := videoKeyframe(packet); ok {
			if len(current) > 0 {
				if err := emit(piece{data: current, keyframe: keyframe, at: at, end: tsClockDuration(pts, 90000)-timestampOffset, ends:true}); err != nil {
					return err
				}
			}
			current = make([]byte, 0, 1<<20)
			current = append(current, pat...)
			current = append(current, pmt...)
			keyframe, at = true, tsClockDuration(pts, 90000)-timestampOffset
		}
		if int64(len(current))+tsPacket>remuxSegmentMax{return ErrLimit}
		current = append(current, packet...)
	}
	if len(current) > 0 {
		return emit(piece{data: current, keyframe: keyframe, at: at})
	}
	return nil
}

// payload returns a transport packet's payload, after its adaptation
// field, and whether it flags a random access point.
func payload(packet []byte) ([]byte, bool) {
	control := packet[3] >> 4 & 0x3
	offset := 4
	random := false
	if control&0x2 != 0 {
		length := int(packet[4])
		random = length > 0 && packet[5]&0x40 != 0
		offset = 5 + length
	}
	if control&0x1 == 0 || offset >= tsPacket {
		return nil, random
	}
	return packet[offset:], random
}

// programMapPID reads the PID of the first program's map from a PAT
// packet.
func programMapPID(packet []byte) (uint16, bool) {
	if packet[1]&0x40 == 0 {
		return 0, false
	}
	data, _ := payload(packet)
	if len(data) < 1 || len(data) < 1+int(data[0])+12 {
		return 0, false
	}
	section := data[1+int(data[0]):]
	// After the 8-byte section header, programs are 4 bytes each; program
	// number 0 is the network PID.
	for entry := section[8:]; len(entry) >= 8; entry = entry[4:] {
		if binary.BigEndian.Uint16(entry) != 0 {
			return binary.BigEndian.Uint16(entry[2:]) & 0x1fff, true
		}
	}
	return 0, false
}

// videoKeyframe reports whether a packet starts a video PES on a random
// access point, and its presentation time in 90 kHz units.
func videoKeyframe(packet []byte) (uint64, bool) {
	if packet[1]&0x40 == 0 {
		return 0, false
	}
	data, random := payload(packet)
	if !random || len(data) < 14 || data[0] != 0 || data[1] != 0 || data[2] != 1 {
		return 0, false
	}
	if data[3] < 0xe0 || data[3] > 0xef || data[7]&0x80 == 0 {
		return 0, false
	}
	p := data[9:14]
	pts := uint64(p[0]>>1&0x7)<<30 | uint64(p[1])<<22 | uint64(p[2]>>1)<<15 | uint64(p[3])<<7 | uint64(p[4]>>1)
	return pts, true
}