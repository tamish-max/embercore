package hephaestus

// Built-in templates using Go html/template syntax.

const emailBasicTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Subject}}</title>
<style>
  body { margin: 0; padding: 0; background-color: #f4f4f4; font-family: {{if .FontFamily}}{{.FontFamily}}{{else}}Arial, Helvetica, sans-serif{{end}}; }
  .wrapper { width: 100%; background-color: #f4f4f4; padding: 20px 0; }
  .container { max-width: 600px; margin: 0 auto; background-color: #ffffff; border-radius: 8px; overflow: hidden; }
  .header { background-color: {{if .PrimaryColor}}{{.PrimaryColor}}{{else}}#333333{{end}}; padding: 24px; text-align: center; }
  .header img { max-width: 150px; height: auto; }
  .header h1 { color: #ffffff; margin: 0; font-size: 24px; }
  .body { padding: 32px 24px; color: #333333; line-height: 1.6; font-size: 16px; }
  .cta { text-align: center; padding: 16px 24px 32px; }
  .cta a { display: inline-block; background-color: {{if .SecondaryColor}}{{.SecondaryColor}}{{else}}{{if .PrimaryColor}}{{.PrimaryColor}}{{else}}#007bff{{end}}{{end}}; color: #ffffff; text-decoration: none; padding: 14px 32px; border-radius: 6px; font-size: 16px; font-weight: bold; }
  .footer { background-color: #f8f8f8; padding: 16px 24px; text-align: center; font-size: 12px; color: #999999; }
  @media only screen and (max-width: 620px) {
    .container { width: 100% !important; border-radius: 0 !important; }
    .body { padding: 24px 16px !important; }
    .cta a { display: block !important; padding: 16px !important; }
  }
</style>
</head>
<body>
<div class="wrapper">
  <div class="container">
    <div class="header">
      {{if .LogoURL}}<img src="{{.LogoURL}}" alt="{{.CompanyName}}">{{else}}<h1>{{if .CompanyName}}{{.CompanyName}}{{else}}{{.Subject}}{{end}}</h1>{{end}}
    </div>
    <div class="body">
      {{if .Headline}}<h2 style="margin-top:0;">{{.Headline}}</h2>{{end}}
      {{.Body}}
    </div>
    {{if .CTAText}}
    <div class="cta">
      <a href="{{if .CTAURL}}{{.CTAURL}}{{else}}#{{end}}">{{.CTAText}}</a>
    </div>
    {{end}}
    <div class="footer">
      {{if .FooterText}}{{.FooterText}}{{else}}&copy; {{.CompanyName}}. All rights reserved.{{end}}
    </div>
  </div>
</div>
</body>
</html>`

const blogStandardTemplate = `---
title: "{{.Title}}"
{{if .Author}}author: "{{.Author}}"{{end}}
{{if .Date}}date: "{{.Date}}"{{end}}
{{if .Description}}description: "{{.Description}}"{{end}}
{{if .Tags}}tags: [{{.Tags}}]{{end}}
---

# {{.Title}}

{{if .Subtitle}}*{{.Subtitle}}*

{{end}}{{.Body}}

{{if .AuthorBio}}---

**About the Author**

{{.AuthorBio}}
{{end}}`

const socialThreadTemplate = `{{if .Title}}📢 {{.Title}}

{{end}}{{range $i, $post := .Posts}}{{$n := inc $i}}{{$n}}/{{$.Total}} {{$post}}

{{end}}{{if .Hashtags}}{{.Hashtags}}{{end}}`

// builtinTemplates maps template names to their content.
var builtinTemplates = map[string]string{
	"email-basic":    emailBasicTemplate,
	"blog-standard":  blogStandardTemplate,
	"social-thread":  socialThreadTemplate,
}
