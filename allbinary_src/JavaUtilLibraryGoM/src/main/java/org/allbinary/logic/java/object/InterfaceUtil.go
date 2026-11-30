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

type InterfaceUtil struct {
}



func NewInterfaceUtil() *InterfaceUtil {
    this := &InterfaceUtil{}
    return this
}


func InterfaceUtil_ViewAll(myClass reflect.Type, lineBreak string) string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        var interfaces []reflect.Type = myClass.GetInterfaces(); _ = interfaces
        stringBuffer.Append(lineBreak)
        stringBuffer.Append("Interfaces: ")
        stringBuffer.Append(lineBreak)
        for index := int(0); index < len(interfaces); index++ {
            stringBuffer.Append("Interface: ")
            stringBuffer.Append(Java_ClassName(interfaces[index]))
            stringBuffer.Append(lineBreak)
        }
        return fmt.Sprint(stringBuffer)
}


func InterfaceUtil_GetClass(interfaceName string, interfaces []reflect.Type) reflect.Type {
        if interfaceName != "" && interfaces != nil && len(interfaces) > 0 {
            for index := int(0); index < len(interfaces); index++ {
                if strings.Index(Java_ClassName(interfaces[index]), string(interfaceName)) >= 0 {
                    return interfaces[index]
                }
            }
        }
        return nil
}


func InterfaceUtil_IsImplemented_1(clazz reflect.Type, anyType any) bool {
        var classes []reflect.Type = reflect.TypeOf(anyType).GetInterfaces(); _ = classes
        for index := int(0); index < len(classes); index++ {
            if strings.Compare(Java_ClassName(clazz), Java_ClassName(classes[index])) == 0 {
                return true
            }
        }
        return false
}

// Java overloads of InterfaceUtil.isImplemented
func InterfaceUtil_IsImplemented(args ...any) bool {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 2 && Java_IsArg[reflect.Type](args[0], pass) && Java_IsArg[any](args[1], pass) {
            return InterfaceUtil_IsImplemented_1(Java_Arg[reflect.Type](args[0]), Java_Arg[any](args[1]))
        }
        if len(args) == 2 && Java_IsArg[string](args[0], pass) && Java_IsArg[any](args[1], pass) {
            return InterfaceUtil_IsImplemented_2(Java_Arg[string](args[0]), Java_Arg[any](args[1]))
        }
    }
    panic("No Java overload of InterfaceUtil.isImplemented for the arguments")
}


func InterfaceUtil_IsImplemented_2(className string, anyType any) bool {
        var classes []reflect.Type = reflect.TypeOf(anyType).GetInterfaces(); _ = classes
        for index := int(0); index < len(classes); index++ {
            if strings.Index(Java_ClassName(classes[index]), string(className)) == 0 {
                return true
            }
        }
        return false
}


func InterfaceUtil_IsImplementedView(clazz reflect.Type, anyType any) string {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        var classes []reflect.Type = reflect.TypeOf(anyType).GetInterfaces(); _ = classes
        stringBuffer.Append("isImplementedView: \n")
        for index := int(0); index < len(classes); index++ {
            stringBuffer.Append(Java_ClassName(clazz))
            stringBuffer.Append(" should be = ")
            stringBuffer.Append(Java_ClassName(classes[index]))
            stringBuffer.Append(Java_ClassName(classes[index]))
            stringBuffer.Append(CommonSeps_GetInstance().NEW_LINE)
        }
        return fmt.Sprint(stringBuffer)
}

