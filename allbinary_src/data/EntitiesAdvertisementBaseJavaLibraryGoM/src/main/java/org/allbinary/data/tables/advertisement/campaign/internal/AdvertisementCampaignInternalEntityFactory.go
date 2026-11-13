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

type AdvertisementCampaignInternalEntityFactory struct {
}

var AdvertisementCampaignInternalEntityFactory_CLASSNAME string = "org.allbinary.data.tables.AdvertisementCampaignEntity"


func NewAdvertisementCampaignInternalEntityFactory() *AdvertisementCampaignInternalEntityFactory {
    this := &AdvertisementCampaignInternalEntityFactory{}
    return this
}


func AdvertisementCampaignInternalEntityFactory_GetInstance() AdvertisementCampaignInternalEntityInterface {
        var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 AdvertisementCampaignInternalEntityInterface) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().ENTITYFACTORYERROR) {
                var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
                logUtil.Put(commonStrings.EXCEPTION, "AdvertisementCampaignEntityFactory", commonStrings.GET_INSTANCE, e)
            }
            tryControl1, tryResult1 = 1, nil; return
                }
            }()
            tryControl1, tryResult1 = 1, func() AdvertisementCampaignInternalEntityInterface { value := any(NewAdvertisementCampaignInternalEntity()); if value == nil { var zero AdvertisementCampaignInternalEntityInterface; return zero }; return value.(AdvertisementCampaignInternalEntityInterface) }(); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}

