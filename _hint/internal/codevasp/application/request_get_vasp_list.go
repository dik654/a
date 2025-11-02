package application

import (
	"encoding/json"
	codecipher_application "fm-go-rpc/internal/codevasp/application/codecipher"
	"fm-go-rpc/internal/codevasp/dto"
	vasp_list_info_repository "fm-go-rpc/internal/web_facade/repository/vasp_list_info"
	"fm-go-rpc/types"
	"fmt"
	"io"
	"net/http"
)

func RequestGetVaspList() (*dto.FindVaspStatusResponse, error) {
	resp, err := codecipher_application.GenerateApiPayload("CODE", "", "SEARCH_VASP_LIST", nil)
	if err != nil {
		return nil, err
	}

	fmt.Println(string(resp))

	url := "https://trapi-dev.codevasp.com/v1/code/vasps"

	var apiResult dto.CodeCipherApiPayloadResponse
	err = json.Unmarshal(resp, &apiResult)
	if err != nil {
		return nil, err
	}

	req, _ := http.NewRequest("GET", url, nil)

	req.Header.Add("accept", "application/json")
	req.Header.Add("X-Code-Req-PubKey", apiResult.PublicKey)
	req.Header.Add("X-Code-Req-Signature", apiResult.Signature)
	req.Header.Add("X-Request-Origin", "code:filmountain")
	req.Header.Add("X-Code-Req-Datetime", apiResult.DateTime)
	req.Header.Add("X-Code-Req-Nonce", fmt.Sprintf("%d", apiResult.Nonce))
	req.Header.Add("content-type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	var getVaspListResult dto.GetVaspListResponse
	err = json.Unmarshal(body, &getVaspListResult)
	if err != nil {
		return nil, err
	}

	err = vasp_list_info_repository.UpsertVaspListInfo(types.DB, &getVaspListResult)
	if err != nil {
		return nil, err
	}
	// payload := map[string]interface{}{
	// 	"currency":                 "USDT",
	// 	"beneficiaryWalletAddress": "0x1234567890123456789012345678901234567890",
	// }

	// resp, err := codecipher_application.GenerateApiPayload("CODE", "BgazvHFl7cErCxkbsrt2Icci0wb8Umb2JkQTnT47k1Y", "SEARCH_ADDRESS", payload)
	// if err != nil {
	// 	return nil, err
	// }

	// fmt.Println(string(resp))

	// var result dto.CodeCipherApiPayloadResponse
	// err = json.Unmarshal(resp, &result)
	// if err != nil {
	// 	return nil, err
	// }

	// url := "https://trapi-dev.codevasp.com/v1/code/VerifyAddress/codexchange"

	// // ➡ STEP 3: Send only payload
	// req, _ := http.NewRequest("POST", url, strings.NewReader(result.Body))

	// req.Header.Add("accept", "application/json")
	// req.Header.Add("X-Code-Req-PubKey", result.PublicKey)
	// req.Header.Add("X-Code-Req-Signature", result.Signature)
	// req.Header.Add("X-Request-Origin", "code:depinpool")
	// req.Header.Add("X-Code-Req-Datetime", result.DateTime)
	// req.Header.Add("X-Code-Req-Nonce", fmt.Sprintf("%d", result.Nonce))
	// req.Header.Add("X-Code-Req-Remote-PubKey", "BgazvHFl7cErCxkbsrt2Icci0wb8Umb2JkQTnT47k1Y")
	// req.Header.Add("content-type", "application/json")

	// res, err := http.DefaultClient.Do(req)
	// if err != nil {
	// 	return nil, err
	// }
	// defer res.Body.Close()

	// body, _ := io.ReadAll(res.Body)
	// fmt.Println(string(body))

	return nil, nil
}
