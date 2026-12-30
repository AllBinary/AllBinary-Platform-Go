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

type BasicTerrainInfo struct {
    Angle IAngle
}

var BasicTerrainInfo_NULL_BASIC_TERRAIN_INFO *BasicTerrainInfo 

func (this *BasicTerrainInfo) initFields() {
    
}


func NewBasicTerrainInfo(angle IAngle) *BasicTerrainInfo {
angle = JavaDesktopDynamic(angle)

javaObject := new(BasicTerrainInfo)
 return JavaInit_NewBasicTerrainInfo(javaObject, javaObject, angle) }
func JavaInit_NewBasicTerrainInfo(this *BasicTerrainInfo, javaSelf any, angle IAngle) *BasicTerrainInfo {
angle = JavaDesktopDynamic(angle)

BasicTerrainInfo_EnsureInitialized()

    
    this.initFields()
        this.Angle = angle
    return this
}


func (this *BasicTerrainInfo) GetAngle() IAngle {
        return this.Angle
}


func (this *BasicTerrainInfo) SetAngle(angle IAngle) {
angle = JavaDesktopDynamic(angle)

        this.Angle = angle
}

var BasicTerrainInfo_classInit JavaClassInit
func BasicTerrainInfo_EnsureInitialized() {
BasicTerrainInfo_classInit.Ensure(func() {
BasicTerrainInfo_NULL_BASIC_TERRAIN_INFO = NewBasicTerrainInfo(AngleFactory_GetInstance().NOT_ANGLE)
})
}
func BasicTerrainInfo_NULL_BASIC_TERRAIN_INFO_Access() **BasicTerrainInfo { BasicTerrainInfo_EnsureInitialized(); return &BasicTerrainInfo_NULL_BASIC_TERRAIN_INFO }
