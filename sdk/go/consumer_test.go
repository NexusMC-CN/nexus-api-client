package nexusapiclient_test

import (
	"context"
	"testing"

	nexusapiclient "github.com/NexusMC-CN/nexus-api-client/sdk/go"
)

func TestPublicConsumerSurface(t *testing.T) {
	client, err := nexusapiclient.New("https://api.example.test", nil, "token")
	if err != nil {
		t.Fatal(err)
	}

	var siteCall func(context.Context, nexusapiclient.Request) (*nexusapiclient.Response, error) = client.Site.ListResources
	var personalCall func(context.Context, nexusapiclient.Request) (*nexusapiclient.Response, error) = client.Personal.CreateResource
	var oauthCall func(context.Context, nexusapiclient.Request) (*nexusapiclient.Response, error) = client.OAuth.GetOAuthUserinfo
	var botCall func(context.Context, nexusapiclient.Request) (*nexusapiclient.Response, error) = client.Bot.ReplyBotEvent
	if siteCall == nil || personalCall == nil || oauthCall == nil || botCall == nil {
		t.Fatal("public operation methods are unavailable")
	}
}
