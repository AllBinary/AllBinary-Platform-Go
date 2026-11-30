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

type AcceptableResponseUtil struct {
    CandidateVector IBasicArrayList
    TagNameVector IBasicArrayList
}

var AcceptableResponseUtil_Instance *AcceptableResponseUtil = NewAcceptableResponseUtil()

func (this *AcceptableResponseUtil) initFields() {
    this.CandidateVector = NewBasicArrayListD()
    this.TagNameVector = NewBasicArrayListD()
}

func NewAcceptableResponseUtil() *AcceptableResponseUtil {
    this := &AcceptableResponseUtil{}
    this.initFields()
    return this
}


func AcceptableResponseUtil_GetInstance() *AcceptableResponseUtil {
        return AcceptableResponseUtil_Instance
}


func init() { AcceptableResponseUtil_StaticBlock1() }

var AcceptableResponseUtil_StaticBlock1Done bool

func AcceptableResponseUtil_StaticBlock1() {
    if AcceptableResponseUtil_StaticBlock1Done { return }
    AcceptableResponseUtil_StaticBlock1Done = true
        TsUtil_GetInstance().HashCode(AcceptableResponseFactory_GetInstance().HTML)
}


func (this *AcceptableResponseUtil) Get(index int) string {
        return func() string { value := any(this.CandidateVector.Get(index)); if value == nil { var zero string; return zero }; return value.(string) }()
}


func (this *AcceptableResponseUtil) GetTagName(index int) string {
        return func() string { value := any(this.TagNameVector.Get(index)); if value == nil { var zero string; return zero }; return value.(string) }()
}


func (this *AcceptableResponseUtil) Size() int {
        return this.CandidateVector.Size()
}

