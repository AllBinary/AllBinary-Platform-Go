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

package ag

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
    . "org/allbinary"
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
var _ = Java_Equals

type ExplosionBasicSound struct {
    CompositeSound
}

var ExplosionBasicSound_SoundInterface ISound 


func NewExplosionBasicSound() *ExplosionBasicSound {
javaObject := new(ExplosionBasicSound)
 return JavaInit_NewExplosionBasicSound(javaObject, javaObject) }
func JavaInit_NewExplosionBasicSound(this *ExplosionBasicSound, javaSelf any) *ExplosionBasicSound {
ExplosionBasicSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/explosion.wav")
    return this
}


func ExplosionBasicSound_GetInstance() ISound {
ExplosionBasicSound_EnsureInitialized()

        return (*ExplosionBasicSound_SoundInterface_Access())
}

var ExplosionBasicSound_classInit JavaClassInit
func ExplosionBasicSound_EnsureInitialized() {
ExplosionBasicSound_classInit.Ensure(func() {
ExplosionBasicSound_SoundInterface = NewExplosionBasicSound()
})
}
func ExplosionBasicSound_SoundInterface_Access() *ISound { ExplosionBasicSound_EnsureInitialized(); return &ExplosionBasicSound_SoundInterface }
