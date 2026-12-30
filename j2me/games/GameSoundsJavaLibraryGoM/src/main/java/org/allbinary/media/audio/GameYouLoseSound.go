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
type GameYouLoseSound struct {
    CompositeSound
}

var GameYouLoseSound_SoundInterface ISound 


func NewGameYouLoseSound() *GameYouLoseSound {
javaObject := new(GameYouLoseSound)
 return JavaInit_NewGameYouLoseSound(javaObject, javaObject) }
func JavaInit_NewGameYouLoseSound(this *GameYouLoseSound, javaSelf any) *GameYouLoseSound {
GameYouLoseSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/youlose.wav")
    return this
}


func GameYouLoseSound_GetInstance() ISound {
GameYouLoseSound_EnsureInitialized()

        return (*GameYouLoseSound_SoundInterface_Access())
}


var GameYouLoseSound_classInit JavaClassInit
func GameYouLoseSound_EnsureInitialized() {
GameYouLoseSound_classInit.Ensure(func() {
GameYouLoseSound_SoundInterface = NewGameYouLoseSound()
})
}
func GameYouLoseSound_SoundInterface_Access() *ISound { GameYouLoseSound_EnsureInitialized(); return &GameYouLoseSound_SoundInterface }
