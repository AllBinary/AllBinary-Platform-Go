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

type XmlRpcAbeLicenseRetrievalClient struct {
    XmlRpcAbeClient
    LogUtil *LogUtil
}


func (this *XmlRpcAbeLicenseRetrievalClient) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}


func NewXmlRpcAbeLicenseRetrievalClient(clientInfo AbeClientInformationInterface) *XmlRpcAbeLicenseRetrievalClient {
    this := &XmlRpcAbeLicenseRetrievalClient{}
        this.XmlRpcAbeClient = *NewXmlRpcAbeClient(clientInfo, "LicServ.getLicense")
        this.initFields()
    return this
}


// throws Exception
func (this *XmlRpcAbeLicenseRetrievalClient) Get_Java(anyType any, cryptInterface CryptInterface) any {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 any) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.EXCEPTION_IN_CLIENT, this, this.CommonStrings.GET, e)
            this.LogUtil.PutF(this.TRYING_OTHER_SERVERS + ExceptionUtil_GetInstance().GetStackTrace(e), this, this.CommonStrings.GET)
            if !strings.HasPrefix(e.Error(), this.HOST_NOT_RESOLVED) {
                tryControl1, tryResult1 = 1, this.TryAnother(anyType); return
            } else {
                XmlRpcAbeClient_IsOnline = false
                panic(errors.New(fmt.Sprint(this.HOST_NOT_RESOLVED_MSG)))
            }
                }
            }()
            var server string = this.GetClientInfo().GetLicenseServer(this.GetServer()); _ = server
            var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
            stringBuffer.Append(this.TRYING)
            stringBuffer.Appendint(this.GetServer())
            stringBuffer.Append(this.SEP)
            stringBuffer.Append(server)
            this.LogUtil.PutF(CommonLabels_GetInstance().START_LABEL + fmt.Sprint(stringBuffer), this, this.CommonStrings.GET)
            var param IBasicArrayList = NewBasicArrayListD(); _ = param
            var xmlRpcClient IXmlRpcClient = NewXmlRpcClient(server); _ = xmlRpcClient
            this.SetClient(xmlRpcClient)
            xmlRpcClient.SetBasicAuthentication(StringUtil_GetInstance().EMPTY_STRING, StringUtil_GetInstance().EMPTY_STRING)
            var hashtable *ABHashtable[any, any] = this.GetClientInfo().ToHashtable(); _ = hashtable
            this.LogUtil.PutF(this.CLIENT_INFO + fmt.Sprint(hashtable), this, this.CommonStrings.GET)
            param.Add(hashtable)
            var result any = xmlRpcClient.ExecuteWithCrypt(this.GetRemoteMethod(), param, cryptInterface); _ = result
            this.LogUtil.PutF(this.RESULT + fmt.Sprint(result), this, this.CommonStrings.GET)
            var resultHashtable *ABHashtable[any, any] = func() *ABHashtable[any, any] { value := any(result); if value == nil { var zero *ABHashtable[any, any]; return zero }; return value.(*ABHashtable[any, any]) }(); _ = resultHashtable
            if !AbeClientLicense_HasRequiredKeys(resultHashtable) {
                this.LogUtil.PutF(this.INVALID, this, this.CommonStrings.GET)
                tryControl1, tryResult1 = 1, this.TryAnother(anyType); return
            }
            var abeLicenseInterface AbeLicenseInterface = NewAbeClientLicense(resultHashtable); _ = abeLicenseInterface
            this.LogUtil.PutF(this.CommonStrings.END + fmt.Sprint(stringBuffer), this, this.CommonStrings.GET)
            XmlRpcAbeClient_IsOnline = true
            tryControl1, tryResult1 = 1, abeLicenseInterface; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}

