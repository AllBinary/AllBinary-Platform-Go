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

type GameConfigurationGauge struct {
    Gauge
}



func NewGameConfigurationGauge(gameConfiguration IGameConfiguration) *GameConfigurationGauge {
gameConfiguration = JavaDesktopDynamic(gameConfiguration)

javaObject := new(GameConfigurationGauge)
 return JavaInit_NewGameConfigurationGauge(javaObject, javaObject, gameConfiguration) }
func JavaInit_NewGameConfigurationGauge(this *GameConfigurationGauge, javaSelf any, gameConfiguration IGameConfiguration) *GameConfigurationGauge {
gameConfiguration = JavaDesktopDynamic(gameConfiguration)

    
        JavaInit_NewGauge(&this.Gauge, javaSelf, gameConfiguration.GetName(), gameConfiguration.IsModifiable(), int(gameConfiguration.GetMaxValue()) - int(gameConfiguration.GetMinValue()), int(gameConfiguration.GetValue()) - int(gameConfiguration.GetMinValue()))
    return this
}

