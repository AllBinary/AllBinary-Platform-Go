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

type StoreFrontComponent struct {
    HttpStoreComponentView
    LogUtil *LogUtil
    NewStoreFrontInterface StoreFrontInterface
}

// The Java class StoreFrontComponent has subclasses so its variables are this interface
type IStoreFrontComponent interface {
    IHttpStoreComponentView
    StoreFrontComponent_() *StoreFrontComponent
    View() string
}

func (this *StoreFrontComponent) StoreFrontComponent_() *StoreFrontComponent {
    return this
}


func (this *StoreFrontComponent) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
}


func NewStoreFrontComponent(transformInfoInterface TransformInfoInterface) *StoreFrontComponent {
    this := &StoreFrontComponent{}
        this.HttpStoreComponentView = *NewHttpStoreComponentView(transformInfoInterface)
        this.initFields()
        this.NewStoreFrontInterface = func() StoreFrontInterface { value := any(NewStoreFront(func() *HttpServletRequest { value := any(this.GetPageContext().GetRequest()); if value == nil { var zero *HttpServletRequest; return zero }; return value.(*HttpServletRequest) }())); if value == nil { var zero StoreFrontInterface; return zero }; return value.(StoreFrontInterface) }()
        if this.NewStoreFrontInterface.GetName() == "" {
            this.NewStoreFrontInterface.SetName(this.GetWeblisketSession().GetStoreName())
        }
    return this
}


// throws Exception
func (this *StoreFrontComponent) View() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().TAGHELPERERROR) {
                this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "view", e)
            }
            panic(e)
                }
            }()
            tryControl1, tryResult1 = 1, this.HttpStoreComponentView.View(); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}

