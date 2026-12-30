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

type BuildingSound struct {
    CompositeSound
}

var BuildingSound_SoundInterface ISound 


func NewBuildingSound() *BuildingSound {
javaObject := new(BuildingSound)
 return JavaInit_NewBuildingSound(javaObject, javaObject) }
func JavaInit_NewBuildingSound(this *BuildingSound, javaSelf any) *BuildingSound {
BuildingSound_EnsureInitialized()

    
        JavaInit_NewCompositeSound(&this.CompositeSound, javaSelf, "resource:/wav/building.wav")
    return this
}


func BuildingSound_GetInstance() ISound {
BuildingSound_EnsureInitialized()

        return (*BuildingSound_SoundInterface_Access())
}

var BuildingSound_classInit JavaClassInit
func BuildingSound_EnsureInitialized() {
BuildingSound_classInit.Ensure(func() {
BuildingSound_SoundInterface = NewBuildingSound()
})
}
func BuildingSound_SoundInterface_Access() *ISound { BuildingSound_EnsureInitialized(); return &BuildingSound_SoundInterface }
