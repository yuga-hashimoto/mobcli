package uitree

import (
	"strings"
	"testing"
)

const sampleAndroidXML = `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?>
<hierarchy rotation="0">
  <node index="0" text="" resource-id="" class="android.widget.FrameLayout" package="com.example.app" content-desc="" checkable="false" checked="false" clickable="false" enabled="true" focusable="false" focused="false" scrollable="false" bounds="[0,0][1080,2400]">
    <node index="0" text="" resource-id="" class="android.widget.LinearLayout" clickable="false" enabled="true" bounds="[0,0][1080,2400]">
      <node index="0" text="Sign In" resource-id="com.example.app:id/btn_login" class="android.widget.Button" clickable="true" enabled="true" bounds="[100,1200][980,1340]" />
      <node index="1" text="" resource-id="com.example.app:id/input_email" class="android.widget.EditText" content-desc="Email address" clickable="true" enabled="true" bounds="[100,800][980,920]" />
      <node index="2" text="" resource-id="" class="android.view.View" clickable="false" enabled="true" bounds="[0,0][0,0]" />
    </node>
  </node>
</hierarchy>`

func TestParseAndroidXML(t *testing.T) {
	tree, err := ParseAndroidXML(sampleAndroidXML)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tree.Elements) != 2 {
		t.Fatalf("expected 2 meaningful elements, got %d: %+v", len(tree.Elements), tree.Elements)
	}
	e1, ok := tree.FindRef("@e1")
	if !ok || e1.Label != "Sign In" || e1.CenterX != 540 || e1.CenterY != 1270 {
		t.Fatalf("unexpected @e1: %+v", e1)
	}
	e2, ok := tree.FindRef("@e2")
	if !ok || e2.ResourceID != "input_email" || e2.Label != "Email address" {
		t.Fatalf("unexpected @e2: %+v", e2)
	}
	txt := tree.RenderText()
	if !strings.Contains(txt, `@e1 Button #btn_login "Sign In" [tap] (540,1270)`) {
		t.Fatalf("unexpected rendered text:\n%s", txt)
	}
	if tree.ReductionPct < 70.0 {
		t.Fatalf("expected >70%% reduction, got %.1f%%", tree.ReductionPct)
	}
}

func TestSmartSelectorsAndSuggestions(t *testing.T) {
	tree, err := ParseAndroidXML(sampleAndroidXML)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	el, ok := tree.FindByText("sign in")
	if !ok || el.Ref != "@e1" {
		t.Fatalf("expected @e1 for FindByText, got %+v (%v)", el, ok)
	}
	el, ok = tree.FindByID("#input_email")
	if !ok || el.Ref != "@e2" {
		t.Fatalf("expected @e2 for FindByID, got %+v (%v)", el, ok)
	}
	matches := tree.Filter("email")
	if len(matches) != 1 || matches[0].Ref != "@e2" {
		t.Fatalf("unexpected Filter matches: %+v", matches)
	}
	hint := tree.SuggestSummary(5)
	if !strings.Contains(hint, "@e1") || !strings.Contains(hint, "Sign In") {
		t.Fatalf("unexpected SuggestSummary: %s", hint)
	}
	if el, ok := tree.Match("", "btn_login"); !ok || el.Ref != "@e1" {
		t.Fatalf("expected Match by id -> @e1, got %+v (%v)", el, ok)
	}
	if _, ok := tree.Match("NonExistent", ""); ok {
		t.Fatalf("expected Match miss for NonExistent")
	}
}

func TestEmptyEditTextUsesHintAsLabel(t *testing.T) {
	xml := `<hierarchy rotation="0"><node text="" hint="Email address" content-desc="" resource-id="com.app:id/email" class="android.widget.EditText" clickable="true" bounds="[10,20][310,120]"/></hierarchy>`
	tree, err := ParseAndroidXML(xml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tree.Elements) != 1 || tree.Elements[0].Label != "Email address" {
		t.Fatalf("expected hint fallback label, got %+v", tree.Elements)
	}
}
