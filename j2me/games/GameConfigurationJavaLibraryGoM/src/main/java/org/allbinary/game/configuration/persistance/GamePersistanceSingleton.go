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

type GamePersistanceSingleton struct {
    KeyValuePersistance
}

var GamePersistanceSingleton_GAME_PERSISTANCE *GamePersistanceSingleton 


func GamePersistanceSingleton_GetInstance() *GamePersistanceSingleton {
GamePersistanceSingleton_EnsureInitialized()

        return (*GamePersistanceSingleton_GAME_PERSISTANCE_Access())
}


func NewGamePersistanceSingleton() *GamePersistanceSingleton {
javaObject := new(GamePersistanceSingleton)
 return JavaInit_NewGamePersistanceSingleton(javaObject, javaObject) }
func JavaInit_NewGamePersistanceSingleton(this *GamePersistanceSingleton, javaSelf any) *GamePersistanceSingleton {
GamePersistanceSingleton_EnsureInitialized()

    
        JavaInit_NewKeyValuePersistance(&this.KeyValuePersistance, javaSelf, GamePersistanceStrings_GetInstance().SAVED_GAME_RECORD_ID)
    return this
}


var GamePersistanceSingleton_classInit JavaClassInit
func GamePersistanceSingleton_EnsureInitialized() {
GamePersistanceSingleton_classInit.Ensure(func() {
GamePersistanceSingleton_GAME_PERSISTANCE = NewGamePersistanceSingleton()
})
}
func GamePersistanceSingleton_GAME_PERSISTANCE_Access() **GamePersistanceSingleton { GamePersistanceSingleton_EnsureInitialized(); return &GamePersistanceSingleton_GAME_PERSISTANCE }
