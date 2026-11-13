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

type TransformInfoHttpFactory struct {
}



func NewTransformInfoHttpFactory() *TransformInfoHttpFactory {
    this := &TransformInfoHttpFactory{}
    return this
}


// throws Exception
func TransformInfoHttpFactory_GetInstance(propertiesHashMap *HashMap, pageContext *PageContext) TransformInfoInterface {
        var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 TransformInfoInterface) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().TAGHELPERFACTORYERROR) {
                var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
                logUtil.Put(commonStrings.EXCEPTION, "TransformInfoFactory", commonStrings.GET_INSTANCE, e)
            }
            panic(e)
                }
            }()
            var weblisketSession *WeblisketSession = NewWeblisketSession(propertiesHashMap, pageContext); _ = weblisketSession
            if !StringValidationUtil_GetInstance().IsEmpty(weblisketSession.GetStoreName()) {
                var storeFrontInterface StoreFrontInterface = StoreFrontFactory_GetInstance(weblisketSession.GetStoreName()); _ = storeFrontInterface
                if storeFrontInterface != nil {
                    tryControl1, tryResult1 = 1, func() TransformInfoInterface { value := any(NewTransformInfoHttpStore(storeFrontInterface, propertiesHashMap, pageContext)); if value == nil { var zero TransformInfoInterface; return zero }; return value.(TransformInfoInterface) }(); return
                } else {
                    panic(errors.New(fmt.Sprint("No StoreFront with: " + weblisketSession.GetStoreName())))
                }
            } else {
                tryControl1, tryResult1 = 1, func() TransformInfoInterface { value := any(NewTransformInfoHttpContext(propertiesHashMap, pageContext)); if value == nil { var zero TransformInfoInterface; return zero }; return value.(TransformInfoInterface) }(); return
            }
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}

