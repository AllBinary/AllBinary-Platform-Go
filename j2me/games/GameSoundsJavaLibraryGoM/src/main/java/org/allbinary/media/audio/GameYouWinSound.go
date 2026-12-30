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
type GameYouWinSound struct {
    CompositeSound
}

var GameYouWinSound_SoundInterface ISound 


func NewGameYouWinSound() *GameYouWinSound {
javaObject := new(GameYouWinSound)
 return JavaInit_NewGameYouWinSound(javaObject, javaObject) }
func JavaInit_NewGameYouWinSound(this *GameYouWinSound, javaSelf any) *GameYouWinSound {
GameYouWinSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/youwin.wav")
    return this
}


func GameYouWinSound_GetInstance() ISound {
GameYouWinSound_EnsureInitialized()

        return (*GameYouWinSound_SoundInterface_Access())
}


var GameYouWinSound_classInit JavaClassInit
func GameYouWinSound_EnsureInitialized() {
GameYouWinSound_classInit.Ensure(func() {
GameYouWinSound_SoundInterface = NewGameYouWinSound()
})
}
func GameYouWinSound_SoundInterface_Access() *ISound { GameYouWinSound_EnsureInitialized(); return &GameYouWinSound_SoundInterface }
