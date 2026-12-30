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

type CommandCurrentSelectionFormFactory struct {
}


func NewCommandCurrentSelectionFormFactory() *CommandCurrentSelectionFormFactory {
javaObject := new(CommandCurrentSelectionFormFactory)
 return JavaInit_NewCommandCurrentSelectionFormFactory(javaObject, javaObject) }
func JavaInit_NewCommandCurrentSelectionFormFactory(this *CommandCurrentSelectionFormFactory, javaSelf any) *CommandCurrentSelectionFormFactory {
    
    return this
}


// throws Exception
func CommandCurrentSelectionFormFactory_GetInstance(title string, items []IABCustomItem, rectangle *Rectangle, formType *FormType, border int, moveForSmallScreen bool, backgroundBasicColor *BasicColor, foregroundBasicColor *BasicColor) IScrollSelectionForm {
        if Features_GetInstance().IsFeature(TouchFeatureFactory_GetInstance().TOUCH_ENABLED) {
            var scrollSelectionForm IScrollSelectionForm = NewCommandCurrentSelectionForm(title, items, border, moveForSmallScreen, backgroundBasicColor, foregroundBasicColor); _ = scrollSelectionForm
            scrollSelectionForm.Init(rectangle, formType)
            return scrollSelectionForm
        } else {
            return ScrollSelectionFormNoneFactory_GetInstance()
        }
    panic("unreachable")
}

