/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type ClientInformationFactory struct {
javaDesktopSelf any

}

// The Java class ClientInformationFactory has subclasses so its variables are this interface
type IClientInformationFactory interface {
    ClientInformationFactory_() *ClientInformationFactory
    GetInstance() IClientInformation
}

func (this *ClientInformationFactory) ClientInformationFactory_() *ClientInformationFactory {
    return this
}


func NewClientInformationFactory() *ClientInformationFactory {
javaObject := new(ClientInformationFactory)
 return JavaInit_NewClientInformationFactory(javaObject, javaObject) }
func JavaInit_NewClientInformationFactory(this *ClientInformationFactory, javaSelf any) *ClientInformationFactory {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *ClientInformationFactory) GetInstance() IClientInformation {
        var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        logUtil.PutF(commonStrings.NOT_IMPLEMENTED, this, commonStrings.GET_INSTANCE)
        var stringUtil *StringUtil = StringUtil_GetInstance(); _ = stringUtil
        return NewClientInformation(stringUtil.NULL_STRING, stringUtil.NULL_STRING, stringUtil.NULL_STRING, stringUtil.NULL_STRING)
}

func (this *ClientInformationFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ClientInformationFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
