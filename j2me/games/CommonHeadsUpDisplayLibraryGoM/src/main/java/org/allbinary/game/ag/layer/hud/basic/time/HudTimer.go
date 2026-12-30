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

package ag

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
    . "org/allbinary"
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
var _ = Java_Equals

type HudTimer struct {
    StartTime int64
    HundredthTime int64
    MaxTime int64
    Modifier int64
    HundrethsString []rune
    TotalDigits int
    PrimitiveLongUtil *PrimitiveLongUtil
    MAX []rune
    GameTickTimeDelayHelper *GameTickTimeDelayHelper
}


func (this *HudTimer) initFields() {
    this.StartTime = int64(-1)
    
    
    
    this.HundrethsString = PrimitiveLongSingleton_GetInstance().ZERO
    this.TotalDigits = 1
    
    this.MAX = []rune{'L', 'O', 'L'}
    this.GameTickTimeDelayHelper = GameTickTimeDelayHelperFactory_GetInstance()
}


func NewHudTimer(maxTime int) *HudTimer {
javaObject := new(HudTimer)
 return JavaInit_NewHudTimer(javaObject, javaObject, maxTime) }
func JavaInit_NewHudTimer(this *HudTimer, javaSelf any, maxTime int) *HudTimer {
    
    this.initFields()
        this.PrimitiveLongUtil = PrimitiveLongUtil_CreatePowerOfTen(maxTime)
        this.MaxTime = int64(maxTime)
    return this
}


func (this *HudTimer) Start() {
        this.HundredthTime = 0
        this.StartTime = this.GameTickTimeDelayHelper.StartTime
}


func (this *HudTimer) Get() int64 {
        return this.HundredthTime
}


func (this *HudTimer) Update() {
        var lastLowerTime int64 = this.HundredthTime; _ = lastLowerTime
        var currentTime int64 = ((this.Modifier + this.GameTickTimeDelayHelper.StartTime) - this.StartTime); _ = currentTime
        if currentTime < 0 {
            currentTime = 0
        }
        this.HundredthTime = currentTime / 100
        if this.HundredthTime >= this.MaxTime {
            if this.StartTime > 0 {
                this.HundrethsString = this.MAX
            }
        } else if lastLowerTime != this.HundredthTime {
            this.HundrethsString = this.PrimitiveLongUtil.GetCharArray(int(this.HundredthTime))
            this.TotalDigits = this.PrimitiveLongUtil.GetCurrentTotalDigits()
        }
}


func (this *HudTimer) Reduce(value int) {
        this.Modifier -= int64(value)
}


func (this *HudTimer) Add(value int) {
        this.Modifier += int64(value)
}


func (this *HudTimer) GetTimeChars() []rune {
        return this.HundrethsString
}


func (this *HudTimer) GetCurrentTotalDigits() int {
        return this.TotalDigits
}
