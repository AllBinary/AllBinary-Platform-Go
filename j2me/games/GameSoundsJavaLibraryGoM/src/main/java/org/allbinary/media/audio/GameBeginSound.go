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

//Use 8hz16bitmono for most J2ME
type GameBeginSound struct {
    CompositeSound
}

var GameBeginSound_SoundInterface ISound 


func NewGameBeginSound() *GameBeginSound {
javaObject := new(GameBeginSound)
 return JavaInit_NewGameBeginSound(javaObject, javaObject) }
func JavaInit_NewGameBeginSound(this *GameBeginSound, javaSelf any) *GameBeginSound {
GameBeginSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/begin.wav")
    return this
}


func GameBeginSound_GetInstance() ISound {
GameBeginSound_EnsureInitialized()

        return (*GameBeginSound_SoundInterface_Access())
}


var GameBeginSound_classInit JavaClassInit
func GameBeginSound_EnsureInitialized() {
GameBeginSound_classInit.Ensure(func() {
GameBeginSound_SoundInterface = NewGameBeginSound()
})
}
func GameBeginSound_SoundInterface_Access() *ISound { GameBeginSound_EnsureInitialized(); return &GameBeginSound_SoundInterface }
