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

type AbFilePath struct {
    AbPath
}



func NewAbFilePath(aPath string) *AbFilePath {
javaObject := new(AbFilePath)
 return JavaInit_NewAbFilePath(javaObject, javaObject, aPath) }
func JavaInit_NewAbFilePath(this *AbFilePath, javaSelf any, aPath string) *AbFilePath {
    
        JavaInit_NewAbPath(&this.AbPath, javaSelf, StringUtil_GetInstance().EMPTY_STRING, StringUtil_GetInstance().EMPTY_STRING)
        var pathData *AbPathData = AbPathData_GetInstance(); _ = pathData
        var abPathUtil *PathUtil = PathUtil_GetInstance(); _ = abPathUtil
        this.Schema = this.GetSchema(aPath)
        this.SetName(pathData.GetNameFromPath(aPath))
        this.SetPath(abPathUtil.Adjust(this.GetPathFromPath(JavaDesktopString(abPathUtil.RemoveNameFromPath(aPath)))))
    return this
}

