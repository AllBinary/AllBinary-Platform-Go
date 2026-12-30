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

type RaceTrackGameFeature struct {
    GameFeature
}

var RaceTrackGameFeature_MINI_MAP IGameFeature 
var RaceTrackGameFeature_AUTO_FINISH_AI IGameFeature 


func NewRaceTrackGameFeature(name string) *RaceTrackGameFeature {
javaObject := new(RaceTrackGameFeature)
 return JavaInit_NewRaceTrackGameFeature(javaObject, javaObject, name) }
func JavaInit_NewRaceTrackGameFeature(this *RaceTrackGameFeature, javaSelf any, name string) *RaceTrackGameFeature {
RaceTrackGameFeature_EnsureInitialized()

    
        JavaInit_NewGameFeature(&this.GameFeature, javaSelf, name)
    return this
}

var RaceTrackGameFeature_classInit JavaClassInit
func RaceTrackGameFeature_EnsureInitialized() {
RaceTrackGameFeature_classInit.Ensure(func() {
RaceTrackGameFeature_MINI_MAP = NewRaceTrackGameFeature("Mini Map")
RaceTrackGameFeature_AUTO_FINISH_AI = NewRaceTrackGameFeature("Auto Finish AI")
})
}
func RaceTrackGameFeature_MINI_MAP_Access() *IGameFeature { RaceTrackGameFeature_EnsureInitialized(); return &RaceTrackGameFeature_MINI_MAP }
func RaceTrackGameFeature_AUTO_FINISH_AI_Access() *IGameFeature { RaceTrackGameFeature_EnsureInitialized(); return &RaceTrackGameFeature_AUTO_FINISH_AI }
