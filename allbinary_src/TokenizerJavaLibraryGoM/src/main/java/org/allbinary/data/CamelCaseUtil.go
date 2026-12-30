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

type CamelCaseUtil struct {
    CommonSeps *CommonSeps
}

var CamelCaseUtil_Instance *CamelCaseUtil 

func (this *CamelCaseUtil) initFields() {
    this.CommonSeps = CommonSeps_GetInstance()
}

func NewCamelCaseUtil() *CamelCaseUtil {
javaObject := new(CamelCaseUtil)
 return JavaInit_NewCamelCaseUtil(javaObject, javaObject) }
func JavaInit_NewCamelCaseUtil(this *CamelCaseUtil, javaSelf any) *CamelCaseUtil {
CamelCaseUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func CamelCaseUtil_GetInstance() *CamelCaseUtil {
CamelCaseUtil_EnsureInitialized()

        return (*CamelCaseUtil_Instance_Access())
}


// throws Exception
func (this *CamelCaseUtil) GetAsCamelCase(string_ string, stringBuilder *StringMaker) string {
        var stringValidationUtil *StringValidationUtil = StringValidationUtil_GetInstance(); _ = stringValidationUtil
        stringBuilder.Delete(0, stringBuilder.Length())
        var list IBasicArrayList = NewBasicArrayListD(); _ = list
        var tokenizer *Tokenizer = NewTokenizer(this.CommonSeps.UNDERSCORE); _ = tokenizer
        tokenizer.GetTokensFromString(string_, list)
        var size int = list.Size(); _ = size
        var word string; _ = word
        for i := int(0); i < size; i++ {
            word = func() string { value := any(list.Get(i)); if value == nil { var zero string; return zero }; return value.(string) }()
            word = func() string { if stringValidationUtil.IsEmpty(word) { return word }; return JavaDesktopString(NewStringMaker().Appendchar(unicode.ToUpper(rune(word[0]))).Append(strings.ToLower(word[1:]))) }()
            stringBuilder.Append(word)
        }
        return JavaDesktopString(stringBuilder)
}


var CamelCaseUtil_classInit JavaClassInit
func CamelCaseUtil_EnsureInitialized() {
CamelCaseUtil_classInit.Ensure(func() {
CamelCaseUtil_Instance = NewCamelCaseUtil()
})
}
func CamelCaseUtil_Instance_Access() **CamelCaseUtil { CamelCaseUtil_EnsureInitialized(); return &CamelCaseUtil_Instance }
