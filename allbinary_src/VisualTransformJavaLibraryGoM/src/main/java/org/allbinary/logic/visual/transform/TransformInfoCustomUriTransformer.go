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

type TransformInfoCustomUriTransformer struct {
    BasicTransformer
}



func NewTransformInfoCustomUriTransformer(abeClientInformation AbeClientInformationInterface, transformInfoInterface TransformInfoInterface) *TransformInfoCustomUriTransformer {
    this := &TransformInfoCustomUriTransformer{}
        this.BasicTransformer = *NewBasicTransformer(abeClientInformation, transformInfoInterface)
        var transformInfoObjectConfigInterface TransformInfoObjectConfigInterface = func() TransformInfoObjectConfigInterface { value := any(TransformInfoObjectConfigAndManipulatorFactory_GetInstance().GetInstance(abeClientInformation, transformInfoInterface)); if value == nil { var zero TransformInfoObjectConfigInterface; return zero }; return value.(TransformInfoObjectConfigInterface) }(); _ = transformInfoObjectConfigInterface
        this.SetURIResolver(func() *URIResolver { value := any(NewCustomUriResolver(transformInfoObjectConfigInterface.GetImportUriPath(), func() *BasicUriResolver { value := any(this.GetURIResolver()); if value == nil { var zero *BasicUriResolver; return zero }; return value.(*BasicUriResolver) }())); if value == nil { var zero *URIResolver; return zero }; return value.(*URIResolver) }())
    return this
}

