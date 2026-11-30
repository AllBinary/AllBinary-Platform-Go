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

type ColorUtil struct {
}

var ColorUtil_Instance *ColorUtil = NewColorUtil()

func NewColorUtil() *ColorUtil {
    this := &ColorUtil{}
    return this
}


func ColorUtil_GetInstance() *ColorUtil {
        return ColorUtil_Instance
}


func (this *ColorUtil) IsGreyishOrWhiteLike(color *Color) bool {
        if max(Color_GetRed() - Color_GetGreen(), -(Color_GetRed() - Color_GetGreen())) > 20 || max(Color_GetRed() - Color_GetBlue(), -(Color_GetRed() - Color_GetBlue())) > 20 || max(Color_GetGreen() - Color_GetBlue(), -(Color_GetGreen() - Color_GetBlue())) > 20 {
            return false
        }
        return true
}


func (this *ColorUtil) IsDark(color *Color) bool {
        if Color_GetRed() < 0x77 && Color_GetRed() < 0x77 && Color_GetRed() < 0x77 {
            return true
        }
        return false
}

