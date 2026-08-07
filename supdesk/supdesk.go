// Package supdesk is the official Go SDK for the SupDesk API.
//
//	client, err := supdesk.New("sd_live_…")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	page, err := client.Submissions.List(ctx, supdesk.SubmissionsListParams{})
//	if err != nil {
//	    return err
//	}
//	for sub, err := range page.All(ctx) {
//	    if err != nil {
//	        return err
//	    }
//	    fmt.Println(sub.Title)
//	}
//
// Webhook verification is synchronous and constant-time:
//
//	event, err := supdesk.ConstructEvent(rawBody, header.Get(supdesk.SignatureHeader), secret)
//
// See the README for the full guide.
package supdesk
