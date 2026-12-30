/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type PCClipWavPlayer struct {
    BasicPlayer
    LogUtil *LogUtil
    Clip Clip
    SourceFormat *AudioFormat
    Samples []int8
    Rate int
    NextStartMicros int64
    Request int64
}

// Implements LineListener, RateControl

var PCClipWavPlayer_NORMAL_RATE int = 100000

func (this *PCClipWavPlayer) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.Clip = NewNullClip()
    this.SourceFormat = (*NullAudioFormat_NULL_AUDIO_FORMAT_Access())
    this.Samples = NullUtil_GetInstance().NULL_BYTE_ARRAY
    this.Rate = PCClipWavPlayer_NORMAL_RATE
    
    
}


func (this *PCClipWavPlayer) GetMediaTime() int64 {
        { // synchronized (this.LockObject)
            var position int64 = this.Clip.GetMicrosecondPosition(); _ = position
            var duration int64 = this.Clip.GetMicrosecondLength(); _ = duration
            var offset int64 = func() int64 { if this.GetLoopCount() < 0 && duration > 0 { return position % duration }; return position }(); _ = offset
            return int64(math.Floor(float64(float64(offset) * float64(this.Rate) / float64(PCClipWavPlayer_NORMAL_RATE)) + 0.5))
        }
    panic("unreachable")
}


// throws MediaException
func (this *PCClipWavPlayer) SetMediaTime(micros int64) int64 {
        { // synchronized (this.LockObject)
            var position int64 = max(0, min(int64(math.Floor(float64(float64(micros) * float64(PCClipWavPlayer_NORMAL_RATE) / float64(this.Rate)) + 0.5)), this.Clip.GetMicrosecondLength())); _ = position
            this.Clip.SetMicrosecondPosition(position)
            if !this.Clip.IsRunning() {
                this.NextStartMicros = position
            }
            return this.GetMediaTime()
        }
    panic("unreachable")
}


func NewPCClipWavPlayer(inputStream IInputStream) *PCClipWavPlayer {
javaObject := new(PCClipWavPlayer)
 return JavaInit_NewPCClipWavPlayer(javaObject, javaObject, inputStream) }
func JavaInit_NewPCClipWavPlayer(this *PCClipWavPlayer, javaSelf any, inputStream IInputStream) *PCClipWavPlayer {
    
    JavaInit_NewBasicPlayer(&this.BasicPlayer, javaSelf)
    this.initFields()
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    failure := Java_ToError(recovered)
                    _ = failure
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.CONSTRUCTOR, failure)
                }
            }()
        var audio *AudioInputStream = AudioSystem_GetAudioInputStream(inputStream); _ = audio
        if res := audio; res != nil { defer res.Close() }
            this.SourceFormat = audio.GetFormat()
            var bytes *ByteArrayOutputStream = NewByteArrayOutputStream(); _ = bytes
            var buffer []int8 = make([]int8, 8192); _ = buffer
            var count int; _ = count
            for (func() int { count = audio.Read(buffer); return count }()) != -1 {
                bytes.Write(buffer, 0, count)
            }
            this.Samples = bytes.ToByteArray()
            this.Clip = this.Open(PCClipWavPlayer_NORMAL_RATE)
            return
        }(); tryControl1 == 1 {
            return this
        }
    return this
}


// throws Exception
func (this *PCClipWavPlayer) Open(newRate int) Clip {
        var frequency float32 = this.SourceFormat.GetSampleRate() * float32(newRate) / float32(PCClipWavPlayer_NORMAL_RATE); _ = frequency
        var playback *AudioFormat = NewAudioFormat(this.SourceFormat.GetEncoding(), frequency, this.SourceFormat.GetSampleSizeInBits(), this.SourceFormat.GetChannels(), this.SourceFormat.GetFrameSize(), frequency, this.SourceFormat.IsBigEndian()); _ = playback
        var raw *AudioInputStream = NewAudioInputStream(NewByteArrayInputStream(this.Samples), playback, len(this.Samples) / playback.GetFrameSize()); _ = raw
        var output *AudioFormat = func() *AudioFormat { if this.SourceFormat.GetChannels() == 1 && this.SourceFormat.GetSampleSizeInBits() == 16 { return NewAudioFormat(this.SourceFormat.GetEncoding(), this.SourceFormat.GetSampleRate(), 16, 2, 4, this.SourceFormat.GetFrameRate(), this.SourceFormat.IsBigEndian()) }; return this.SourceFormat }(); _ = output
        var opened Clip = AudioSystem_GetClip(); _ = opened
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 Clip) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    failure := Java_ToError(recovered)
                    _ = failure
            opened.Close()
            panic(failure)
                }
            }()
        var stream *AudioInputStream = func() *AudioInputStream { if newRate == PCClipWavPlayer_NORMAL_RATE && output == this.SourceFormat { return raw }; return AudioSystem_GetAudioInputStream(output, raw) }(); _ = stream
        if res := stream; res != nil { defer res.Close() }
            opened.Open(stream)
            if Boolean_GetBoolean("allbinary.test.mute") {
                if !opened.IsControlSupported(BooleanControl_Type.MUTE) {
                    panic(errors.New(JavaDesktopString("The test requires a mute-capable mixer")))
                }
                (func() *BooleanControl { value := any(opened.GetControl(BooleanControl_Type.MUTE)); if value == nil { var zero *BooleanControl; return zero }; return value.(*BooleanControl) }()).SetValue(true)
            }
            opened.AddLineListener(this)
            tryControl1, tryResult1 = 1, opened; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func (this *PCClipWavPlayer) GetRate() int {
        { // synchronized (this.LockObject)
            return this.Rate
        }
    panic("unreachable")
}


func (this *PCClipWavPlayer) GetMinRate() int {
        return PCClipWavPlayer_NORMAL_RATE / 2
}


func (this *PCClipWavPlayer) GetMaxRate() int {
        return PCClipWavPlayer_NORMAL_RATE * 4
}


func (this *PCClipWavPlayer) SetRate(requested int) int {
        { // synchronized (this.LockObject)
            var next int = min(this.GetMaxRate(), max(this.GetMinRate(), requested)); _ = next
            if next == this.Rate || !this.Clip.IsOpen() {
                return this.Rate
            }
            if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        failure := Java_ToError(recovered)
                        _ = failure
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.PROCESS, failure)
                    }
                }()
                var replacement Clip = this.Open(next); _ = replacement
                var previous Clip = this.Clip; _ = previous
                var volume float32 = this.GetVolume(); _ = volume
                var active bool = previous.IsRunning(); _ = active
                var position int64 = this.GetMediaTime(); _ = position
                previous.RemoveLineListener(this)
                previous.Stop()
                this.Clip = replacement
                this.Rate = next
                previous.Close()
                this.SetVolumeF(min(1, volume))
                this.SetMediaTime(position)
                if active {
                    this.NextStartMicros = 0
                    replacement.Loop(this.ClipRepeatCount())
                    replacement.Start()
                }
                return
            }(); tryControl1 == 1 {
                return tryResult1
            }
            return this.Rate
        }
    panic("unreachable")
}


func (this *PCClipWavPlayer) Close() {
        { // synchronized (this.LockObject)
            this.Request++
            this.Clip.RemoveLineListener(this)
            this.Clip.Stop()
            this.Clip.Close()
            this.Samples = NullUtil_GetInstance().NULL_BYTE_ARRAY
            this.SetState(Player_CLOSED)
        }
}


func (this *PCClipWavPlayer) GetContentType() string {
        return StringUtil_GetInstance().EMPTY_STRING
}


// throws MediaException
func (this *PCClipWavPlayer) Start() {
        { // synchronized (this.LockObject)
            this.SetState(Player_STARTED)
            var token int64 = Java_PreIncrement(&this.Request); _ = token
            MusicThreadPool_GetInstance().RunTask(NewPCClipWavPlayer_Anonymous1(this, token, NewARunnable()))
        }
}


func (this *PCClipWavPlayer) ClipRepeatCount() int {
        var count int = this.GetLoopCount(); _ = count
        return func() int { if count < 0 { return Clip_LOOP_CONTINUOUSLY }; return max(0, count - 1) }()
}


// throws Exception
func (this *PCClipWavPlayer) Start2(token int64) {
        { // synchronized (this.LockObject)
            if token != this.Request || this.GetState() == Player_CLOSED {
                return
            }
            this.Clip.SetMicrosecondPosition(this.NextStartMicros)
            this.NextStartMicros = 0
            this.Clip.Loop(this.ClipRepeatCount())
            this.Clip.Start()
            this.BasicPlayer.Start()
        }
}


// throws MediaException
func (this *PCClipWavPlayer) Stop() {
        { // synchronized (this.LockObject)
            this.Request++
            this.Clip.Stop()
            this.BasicPlayer.Stop()
        }
}


func (this *PCClipWavPlayer) GetControl(controlType string) Control {
        if ("RateControl" == controlType) || ("javax.microedition.media.control.RateControl" == controlType) {
            return this
        }
        return NewNullControl()
}


func (this *PCClipWavPlayer) GetControls() []Control {
        return []Control{this}
}


func (this *PCClipWavPlayer) SetVolume(leftVolume int, rightVolume int) {
        var louder int = max(leftVolume, rightVolume); _ = louder
        this.SetVolumeF(float32(louder) / 100.0)
        if this.Clip.IsControlSupported(FloatControl_Type.BALANCE) {
            var balance *FloatControl = func() *FloatControl { value := any(this.Clip.GetControl(FloatControl_Type.BALANCE)); if value == nil { var zero *FloatControl; return zero }; return value.(*FloatControl) }(); _ = balance
            balance.SetValue(func() float32 { if louder == 0 { return 0.0 }; return float32((rightVolume - leftVolume)) / float32(louder) }())
        }
}


func (this *PCClipWavPlayer) GetVolume() float32 {
        var masterGainFloatControl *FloatControl = func() *FloatControl { value := any(this.Clip.GetControl(FloatControl_Type.MASTER_GAIN)); if value == nil { var zero *FloatControl; return zero }; return value.(*FloatControl) }(); _ = masterGainFloatControl
        return float32(math.Pow(float64(10), float64(masterGainFloatControl.GetValue() / 20)))
}


func (this *PCClipWavPlayer) SetVolumeF(volume float32) {
        if volume < 0 || volume > 1 {
            panic(errors.New(JavaDesktopString("Volume: " + JavaDesktopString(volume))))
        }
        var masterGainFloatControl *FloatControl = func() *FloatControl { value := any(this.Clip.GetControl(FloatControl_Type.MASTER_GAIN)); if value == nil { var zero *FloatControl; return zero }; return value.(*FloatControl) }(); _ = masterGainFloatControl
        var gain float32 = func() float32 { if volume == 0.0 { return masterGainFloatControl.GetMinimum() }; return 20 * float32(math.Log10(float64(volume))) }(); _ = gain
        masterGainFloatControl.SetValue(max(masterGainFloatControl.GetMinimum(), min(gain, masterGainFloatControl.GetMaximum())))
}


func (this *PCClipWavPlayer) GetDuration() int64 {
        return this.Clip.GetMicrosecondLength() / 1000
}


func (this *PCClipWavPlayer) Update(event *LineEvent) {
        { // synchronized (this.LockObject)
            if event.GetLine() != this.Clip || this.GetState() == Player_CLOSED {
                return
            }
            if Java_Equals(event.GetType(), LineEvent_Type.STOP) {
                if this.Clip.IsRunning() || this.Clip.GetFramePosition() < this.Clip.GetFrameLength() {
                    return
                }
                this.SetState(Player_PREFETCHED)
                var size int = this.ListenersList.Size(); _ = size
                for index := int(0); index < size; index++ {
                    var listener PlayerListener = func() PlayerListener { value := any(this.ListenersList.Get(index)); if value == nil { var zero PlayerListener; return zero }; return value.(PlayerListener) }(); _ = listener
                    listener.PlayerUpdate(this, PlayerListener_END_OF_MEDIA, nil)
                }
            }
        }
}

// Java anonymous class body: new ARunnable() { ... }
type PCClipWavPlayer_Anonymous1 struct {
    ARunnable
    Outer *PCClipWavPlayer
    jcapture_token int64
}

func NewPCClipWavPlayer_Anonymous1(outer *PCClipWavPlayer, jcapture_token int64, base *ARunnable) *PCClipWavPlayer_Anonymous1 {
javaObject := new(PCClipWavPlayer_Anonymous1)
 return JavaInit_NewPCClipWavPlayer_Anonymous1(javaObject, javaObject, outer, jcapture_token, base) }
func JavaInit_NewPCClipWavPlayer_Anonymous1(this *PCClipWavPlayer_Anonymous1, javaSelf any, outer *PCClipWavPlayer, jcapture_token int64, base *ARunnable) *PCClipWavPlayer_Anonymous1 {
    
    this.ARunnable = *base
this.ARunnable.JavaDesktopSetSelf(javaSelf)
    this.Outer = outer
    this.jcapture_token = jcapture_token
    return this
}

            func (jself *PCClipWavPlayer_Anonymous1) Run() {
                this := jself.Outer
                _ = this
                token := jself.jcapture_token
                _ = token
                    if tryControl1 := func() (tryControl1 int) {
                        defer func() {
                            if recovered := recover(); recovered != nil {
                                e := Java_ToError(recovered)
                                _ = e
                        PreLogUtil_PutOE(this.CommonStrings.EXCEPTION, this, this.CommonStrings.PROCESS, e)
                            }
                        }()
                        this.Start2(token)
                        return
                    }(); tryControl1 == 1 {
                        return
                    }
            }
