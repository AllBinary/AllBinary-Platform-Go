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

type PlatformKeyFactory struct {
}

var PlatformKeyFactory_Instance any 

func NewPlatformKeyFactory() *PlatformKeyFactory {
javaObject := new(PlatformKeyFactory)
 return JavaInit_NewPlatformKeyFactory(javaObject, javaObject) }
func JavaInit_NewPlatformKeyFactory(this *PlatformKeyFactory, javaSelf any) *PlatformKeyFactory {
PlatformKeyFactory_EnsureInitialized()

    
    return this
}


func PlatformKeyFactory_GetInstance() *PlatformKeyFactory {
PlatformKeyFactory_EnsureInitialized()

        if (*PlatformKeyFactory_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*PlatformKeyFactory_Instance_Access()) = NewPlatformKeyFactory()
        }
        return func() *PlatformKeyFactory { value := any((*PlatformKeyFactory_Instance_Access())); if value == nil { var zero *PlatformKeyFactory; return zero }; return value.(*PlatformKeyFactory) }()
}


func (this *PlatformKeyFactory) GetString(keyCode int) string {
        return J2MEGameKey_GetString(keyCode)
}


func (this *PlatformKeyFactory) IsSubmission(input IInput) bool {
input = JavaDesktopDynamic(input)

        return J2MEKeyFactory_GetInstance().IsSubmission(input)
}


func (this *PlatformKeyFactory) IsDelete(input IInput) bool {
input = JavaDesktopDynamic(input)

        return J2MEKeyFactory_GetInstance().IsDelete(input)
}


func (this *PlatformKeyFactory) IsBackSpace(input IInput) bool {
input = JavaDesktopDynamic(input)

        return J2MEKeyFactory_GetInstance().IsBackSpace(input)
}


func (this *PlatformKeyFactory) IsLeft(input IInput) bool {
input = JavaDesktopDynamic(input)

        return J2MEKeyFactory_GetInstance().IsLeft(input)
}


func (this *PlatformKeyFactory) IsRight(input IInput) bool {
input = JavaDesktopDynamic(input)

        return J2MEKeyFactory_GetInstance().IsRight(input)
}


func (this *PlatformKeyFactory) IsUp(input IInput) bool {
input = JavaDesktopDynamic(input)

        return J2MEKeyFactory_GetInstance().IsUp(input)
}


func (this *PlatformKeyFactory) IsDown(input IInput) bool {
input = JavaDesktopDynamic(input)

        return J2MEKeyFactory_GetInstance().IsDown(input)
}


func (this *PlatformKeyFactory) IsEnter(input IInput) bool {
input = JavaDesktopDynamic(input)

        return J2MEKeyFactory_GetInstance().IsEnter(input)
}


var PlatformKeyFactory_classInit JavaClassInit
func PlatformKeyFactory_EnsureInitialized() {
PlatformKeyFactory_classInit.Ensure(func() {
PlatformKeyFactory_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func PlatformKeyFactory_Instance_Access() *any { PlatformKeyFactory_EnsureInitialized(); return &PlatformKeyFactory_Instance }
