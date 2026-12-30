/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2002 AllBinary 
 *  
 * By agreeing to this license you and any business entity you represent are 
 * legally bound to the AllBinary Open License Version 1 legal agreement. 
 *  
 * You may obtain the AllBinary Open License Version 1 legal agreement from 
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
 *  
 * Created By: Travis Berthelot  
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

type SelectBuildingSound struct {
    CompositeSound
}

var SelectBuildingSound_SoundInterface ISound 


func NewSelectBuildingSound() *SelectBuildingSound {
javaObject := new(SelectBuildingSound)
 return JavaInit_NewSelectBuildingSound(javaObject, javaObject) }
func JavaInit_NewSelectBuildingSound(this *SelectBuildingSound, javaSelf any) *SelectBuildingSound {
SelectBuildingSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/select_building.wav")
    return this
}


func SelectBuildingSound_GetInstance() ISound {
SelectBuildingSound_EnsureInitialized()

        return (*SelectBuildingSound_SoundInterface_Access())
}

var SelectBuildingSound_classInit JavaClassInit
func SelectBuildingSound_EnsureInitialized() {
SelectBuildingSound_classInit.Ensure(func() {
SelectBuildingSound_SoundInterface = NewSelectBuildingSound()
})
}
func SelectBuildingSound_SoundInterface_Access() *ISound { SelectBuildingSound_EnsureInitialized(); return &SelectBuildingSound_SoundInterface }
