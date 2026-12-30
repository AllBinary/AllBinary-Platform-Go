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

type DropWeaponSound struct {
    CompositeSound
}

var DropWeaponSound_SoundInterface ISound 


func NewDropWeaponSound() *DropWeaponSound {
javaObject := new(DropWeaponSound)
 return JavaInit_NewDropWeaponSound(javaObject, javaObject) }
func JavaInit_NewDropWeaponSound(this *DropWeaponSound, javaSelf any) *DropWeaponSound {
DropWeaponSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/mine.wav")
    return this
}


func DropWeaponSound_GetInstance() ISound {
DropWeaponSound_EnsureInitialized()

        return (*DropWeaponSound_SoundInterface_Access())
}

var DropWeaponSound_classInit JavaClassInit
func DropWeaponSound_EnsureInitialized() {
DropWeaponSound_classInit.Ensure(func() {
DropWeaponSound_SoundInterface = NewDropWeaponSound()
})
}
func DropWeaponSound_SoundInterface_Access() *ISound { DropWeaponSound_EnsureInitialized(); return &DropWeaponSound_SoundInterface }
