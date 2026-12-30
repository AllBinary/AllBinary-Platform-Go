/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type NoSound struct {
    Sound
}

var NoSound_Instance *NoSound 


func NoSound_GetInstance() *NoSound {
NoSound_EnsureInitialized()

        return (*NoSound_Instance_Access())
}


func NewNoSound() *NoSound {
javaObject := new(NoSound)
 return JavaInit_NewNoSound(javaObject, javaObject) }
func JavaInit_NewNoSound(this *NoSound, javaSelf any) *NoSound {
NoSound_EnsureInitialized()

    
        JavaInit_NewSound(&this.Sound, javaSelf, StringUtil_GetInstance().EMPTY_STRING)
        this.SetPlayerP((*NoPlayer_NO_PLAYER_Access()))
    return this
}


var NoSound_classInit JavaClassInit
func NoSound_EnsureInitialized() {
NoSound_classInit.Ensure(func() {
NoSound_Instance = NewNoSound()
})
}
func NoSound_Instance_Access() **NoSound { NoSound_EnsureInitialized(); return &NoSound_Instance }
