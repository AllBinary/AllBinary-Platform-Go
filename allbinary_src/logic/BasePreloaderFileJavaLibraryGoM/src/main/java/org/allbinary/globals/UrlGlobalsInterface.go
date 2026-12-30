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

type UrlGlobalsInterface struct {
javaDesktopSelf any

}

// The Java class UrlGlobalsInterface has subclasses so its variables are this interface
type IUrlGlobalsInterface interface {
    UrlGlobalsInterface_() *UrlGlobalsInterface
    GetMainPath() string
    GetTestHtmlPath() string
    GetWebappPath() string
    IsTestingMode() bool
}

func (this *UrlGlobalsInterface) UrlGlobalsInterface_() *UrlGlobalsInterface {
    return this
}


func NewUrlGlobalsInterface() *UrlGlobalsInterface {
javaObject := new(UrlGlobalsInterface)
 return JavaInit_NewUrlGlobalsInterface(javaObject, javaObject) }
func JavaInit_NewUrlGlobalsInterface(this *UrlGlobalsInterface, javaSelf any) *UrlGlobalsInterface {
this.javaDesktopSelf = javaSelf

    
    return this
}


// throws Exception
func (this *UrlGlobalsInterface) GetMainPath() string {
        return StringUtil_GetInstance().EMPTY_STRING
}


func (this *UrlGlobalsInterface) GetTestHtmlPath() string {
        return StringUtil_GetInstance().EMPTY_STRING
}


func (this *UrlGlobalsInterface) GetWebappPath() string {
        return StringUtil_GetInstance().EMPTY_STRING
}


func (this *UrlGlobalsInterface) IsTestingMode() bool {
        return false
}


func (this *UrlGlobalsInterface) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *UrlGlobalsInterface) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
