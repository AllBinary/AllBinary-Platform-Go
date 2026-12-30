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

type SystemProperties struct {
    CommonStrings *CommonStrings
    OS_NAME string
    OS_ARCH string
    OS_VERSION string
    USER_HOME string
}

var SystemProperties_Instance *SystemProperties 

func (this *SystemProperties) initFields() {
    this.CommonStrings = CommonStrings_GetInstance()
    this.OS_NAME = "os.name"
    this.OS_ARCH = "os.arch"
    this.OS_VERSION = "os.version"
    this.USER_HOME = "user.home"
}


func SystemProperties_GetInstance() *SystemProperties {
SystemProperties_EnsureInitialized()

        return (*SystemProperties_Instance_Access())
}


func NewSystemProperties() *SystemProperties {
javaObject := new(SystemProperties)
 return JavaInit_NewSystemProperties(javaObject, javaObject) }
func JavaInit_NewSystemProperties(this *SystemProperties, javaSelf any) *SystemProperties {
SystemProperties_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *SystemProperties) GetName() string {
        return System_GetProperty(this.OS_NAME)
}


func (this *SystemProperties) GetArch() string {
        return System_GetProperty(this.OS_ARCH)
}


func (this *SystemProperties) GetVersion() string {
        return System_GetProperty(this.OS_VERSION)
}


func (this *SystemProperties) GetUserHomePath() string {
        return System_GetProperty(this.USER_HOME)
}


func (this *SystemProperties) GetJavaHome() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            PreLogUtil_PutOE(this.CommonStrings.EXCEPTION, this, "getJavaHome()", e)
            tryControl1, tryResult1 = 1, StringUtil_GetInstance().NULL_STRING; return
                }
            }()
            tryControl1, tryResult1 = 1, System_GetProperty("java.java.home"); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func (this *SystemProperties) GetTempDir() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            PreLogUtil_PutOE(this.CommonStrings.EXCEPTION, this, "getTempDir()", e)
            tryControl1, tryResult1 = 1, StringUtil_GetInstance().NULL_STRING; return
                }
            }()
            tryControl1, tryResult1 = 1, System_GetProperty("java.io.tmpdir"); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func (this *SystemProperties) GetLibraryPath() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            PreLogUtil_PutOE(this.CommonStrings.EXCEPTION, this, "getLibraryPath()", e)
            tryControl1, tryResult1 = 1, StringUtil_GetInstance().NULL_STRING; return
                }
            }()
            tryControl1, tryResult1 = 1, System_GetProperty("java.library.path"); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func (this *SystemProperties) GetClassPath() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            PreLogUtil_PutOE(this.CommonStrings.EXCEPTION, this, "getClassPath()", e)
            tryControl1, tryResult1 = 1, StringUtil_GetInstance().NULL_STRING; return
                }
            }()
            tryControl1, tryResult1 = 1, System_GetProperty("java.class.path"); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func (this *SystemProperties) GetUserHome() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            PreLogUtil_PutOE(this.CommonStrings.EXCEPTION, this, "getUserHome()", e)
            tryControl1, tryResult1 = 1, StringUtil_GetInstance().NULL_STRING; return
                }
            }()
            tryControl1, tryResult1 = 1, System_GetProperty("user.home"); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func (this *SystemProperties) GetUserDir() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            PreLogUtil_PutOE(this.CommonStrings.EXCEPTION, this, "getUserDir()", e)
            tryControl1, tryResult1 = 1, StringUtil_GetInstance().NULL_STRING; return
                }
            }()
            tryControl1, tryResult1 = 1, System_GetProperty("user.dir"); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func (this *SystemProperties) PrintUsage(anyType any) {
        fmt.Println(JavaDesktopString(NewStringMaker().Append("Usage: java -cp ").Append(this.GetClassPath()).Append(CommonSeps_GetInstance().SPACE).Append(Java_ClassName(reflect.TypeOf(anyType)))))
}

var SystemProperties_classInit JavaClassInit
func SystemProperties_EnsureInitialized() {
SystemProperties_classInit.Ensure(func() {
SystemProperties_Instance = NewSystemProperties()
})
}
func SystemProperties_Instance_Access() **SystemProperties { SystemProperties_EnsureInitialized(); return &SystemProperties_Instance }
