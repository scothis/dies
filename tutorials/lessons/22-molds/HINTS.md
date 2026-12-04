## Hint

`os.ReadFile(file)`, then `dieunstructured.NewMolds(dieunstructured.StaticSpecs{WidgetKind.GroupVersion(): doc})`.

## Hint

`return molds.Blank(WidgetKind)`

## Hint

`return molds.Cast(d)`

## Hint

Cast `d`, stamp what `Cast` returns with `m.Node().Field("spec").Field("hosts").Item("name", host).Field("weight").Set(weight)`, and return `die.ReleaseApplyPatch` of the stamp.
