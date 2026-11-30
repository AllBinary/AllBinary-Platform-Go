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

type ParamsUtil struct {
}



func NewParamsUtil() *ParamsUtil {
    this := &ParamsUtil{}
    return this
}


func ParamsUtil_ViewParams(params []reflect.Type) string {
        if params != nil {
            var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
            for index := int(0); index < len(params); index++ {
                stringBuffer.Append(" ")
                stringBuffer.Append(Java_ClassName(params[index]))
            }
            return fmt.Sprint(stringBuffer)
        } else {
            return "Params Null"
        }
    panic("unreachable")
}

