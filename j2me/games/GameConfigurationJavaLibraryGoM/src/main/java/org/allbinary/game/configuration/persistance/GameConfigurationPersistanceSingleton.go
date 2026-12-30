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

type GameConfigurationPersistanceSingleton struct {
    KeyValuePersistance
}

var GameConfigurationPersistanceSingleton_GAME_PERSISTANCE *GameConfigurationPersistanceSingleton 


func GameConfigurationPersistanceSingleton_GetInstance() *GameConfigurationPersistanceSingleton {
GameConfigurationPersistanceSingleton_EnsureInitialized()

        return (*GameConfigurationPersistanceSingleton_GAME_PERSISTANCE_Access())
}


func NewGameConfigurationPersistanceSingleton() *GameConfigurationPersistanceSingleton {
javaObject := new(GameConfigurationPersistanceSingleton)
 return JavaInit_NewGameConfigurationPersistanceSingleton(javaObject, javaObject) }
func JavaInit_NewGameConfigurationPersistanceSingleton(this *GameConfigurationPersistanceSingleton, javaSelf any) *GameConfigurationPersistanceSingleton {
GameConfigurationPersistanceSingleton_EnsureInitialized()

    
        JavaInit_NewKeyValuePersistance(&this.KeyValuePersistance, javaSelf, GamePersistanceStrings_GetInstance().SAVED_GAME_CONFIGURATION_RECORD_ID)
    return this
}


var GameConfigurationPersistanceSingleton_classInit JavaClassInit
func GameConfigurationPersistanceSingleton_EnsureInitialized() {
GameConfigurationPersistanceSingleton_classInit.Ensure(func() {
GameConfigurationPersistanceSingleton_GAME_PERSISTANCE = NewGameConfigurationPersistanceSingleton()
})
}
func GameConfigurationPersistanceSingleton_GAME_PERSISTANCE_Access() **GameConfigurationPersistanceSingleton { GameConfigurationPersistanceSingleton_EnsureInitialized(); return &GameConfigurationPersistanceSingleton_GAME_PERSISTANCE }
