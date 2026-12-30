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

type GravityUtil struct {
    GAME_GRAVITY_VELOCITY int
    MAX_GAME_VELOCITY int
}

var GravityUtil_Instance *GravityUtil 

func (this *GravityUtil) initFields() {
    this.GAME_GRAVITY_VELOCITY = 1800
    this.MAX_GAME_VELOCITY = 18000
}

func NewGravityUtil() *GravityUtil {
javaObject := new(GravityUtil)
 return JavaInit_NewGravityUtil(javaObject, javaObject) }
func JavaInit_NewGravityUtil(this *GravityUtil, javaSelf any) *GravityUtil {
GravityUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func GravityUtil_GetInstance() *GravityUtil {
GravityUtil_EnsureInitialized()

        return (*GravityUtil_Instance_Access())
}


func (this *GravityUtil) Process(velocityProperties IBasicVelocityProperties, customGravity int) {
velocityProperties = JavaDesktopDynamic(velocityProperties)

        velocityProperties.GetVelocityYBasicDecimalP().Addint(customGravity)
}

var GravityUtil_classInit JavaClassInit
func GravityUtil_EnsureInitialized() {
GravityUtil_classInit.Ensure(func() {
GravityUtil_Instance = NewGravityUtil()
})
}
func GravityUtil_Instance_Access() **GravityUtil { GravityUtil_EnsureInitialized(); return &GravityUtil_Instance }
