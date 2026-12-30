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

type GameSpeed struct {
}

var GameSpeed_Instance *GameSpeed 

func NewGameSpeed() *GameSpeed {
javaObject := new(GameSpeed)
 return JavaInit_NewGameSpeed(javaObject, javaObject) }
func JavaInit_NewGameSpeed(this *GameSpeed, javaSelf any) *GameSpeed {
GameSpeed_EnsureInitialized()

    
    return this
}


func (this *GameSpeed) GetSpeed() int {
        var speedGameConfiguration IGameConfiguration = GameConfigurationCentral_GetInstance().SPEED; _ = speedGameConfiguration
        return (int(speedGameConfiguration.GetMaxValue()) - int(speedGameConfiguration.GetValue()) + 1)
}


func (this *GameSpeed) GetDelay() int {
        var speedGameConfiguration IGameConfiguration = GameConfigurationCentral_GetInstance().SPEED; _ = speedGameConfiguration
        return 19 * (int(speedGameConfiguration.GetMaxValue()) - int(speedGameConfiguration.GetValue()))
}


func GameSpeed_GetInstance() *GameSpeed {
GameSpeed_EnsureInitialized()

        return (*GameSpeed_Instance_Access())
}


var GameSpeed_classInit JavaClassInit
func GameSpeed_EnsureInitialized() {
GameSpeed_classInit.Ensure(func() {
GameSpeed_Instance = NewGameSpeed()
})
}
func GameSpeed_Instance_Access() **GameSpeed { GameSpeed_EnsureInitialized(); return &GameSpeed_Instance }
