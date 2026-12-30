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

type AdConfiguration struct {
javaDesktopSelf any

    INNERACTIVE string
    LEADBOLT string
    ADMOB string
}

// The Java class AdConfiguration has subclasses so its variables are this interface
type IAdConfiguration interface {
    AdConfiguration_() *AdConfiguration
    GetValidAdSpots() []*Direction
    Process(gameState *GameState)
    ProcessDemo(state int)
    SetShowAds()
    SetToggleAds(showAds bool)
    IsShowAds() bool
}

func (this *AdConfiguration) AdConfiguration_() *AdConfiguration {
    return this
}


func (this *AdConfiguration) initFields() {
    
    
    
}


func NewAdConfiguration(advertIdArray []any) *AdConfiguration {
javaObject := new(AdConfiguration)
 return JavaInit_NewAdConfiguration(javaObject, javaObject, advertIdArray) }
func JavaInit_NewAdConfiguration(this *AdConfiguration, javaSelf any, advertIdArray []any) *AdConfiguration {
this.javaDesktopSelf = javaSelf

    
    this.initFields()
        this.INNERACTIVE = func() string { value := any(advertIdArray[0]); if value == nil { var zero string; return zero }; return value.(string) }()
        this.ADMOB = func() string { value := any(advertIdArray[1]); if value == nil { var zero string; return zero }; return value.(string) }()
        this.LEADBOLT = func() string { value := any(advertIdArray[2]); if value == nil { var zero string; return zero }; return value.(string) }()
    return this
}


func (this *AdConfiguration) GetValidAdSpots() []*Direction {
        return make([]*Direction, 0)
}


func (this *AdConfiguration) Process(gameState *GameState) {
}


func (this *AdConfiguration) ProcessDemo(state int) {
}


func (this *AdConfiguration) SetShowAds() {
}


func (this *AdConfiguration) SetToggleAds(showAds bool) {
}


func (this *AdConfiguration) IsShowAds() bool {
        return true
}

func (this *AdConfiguration) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AdConfiguration) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
