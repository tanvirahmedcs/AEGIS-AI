#!/usr/bin/env python3
"""Extract Pydantic settings fields and Strix JSON/env precedence from pinned source."""
from __future__ import annotations
import argparse
import json
import sys
from pathlib import Path

def alias_names(value):
    if value is None:
        return []
    if hasattr(value, "choices"):
        return [str(x) for x in value.choices if isinstance(x, str)]
    if isinstance(value, str):
        return [value]
    return [str(value)]

def field_record(name, field):
    aliases = []
    if field.alias:
        aliases.append(str(field.alias))
    for alias in alias_names(field.validation_alias):
        if alias not in aliases:
            aliases.append(alias)
    secret = not field.repr
    default = None
    if not secret:
        if field.default_factory is not None:
            default = {"factory": getattr(field.default_factory, "__name__", repr(field.default_factory))}
        elif str(field.default).endswith("PydanticUndefined"):
            default = "required"
        else:
            try:
                json.dumps(field.default)
                default = field.default
            except TypeError:
                default = repr(field.default)
    return {
        "field": name,
        "annotation": str(field.annotation),
        "aliases": aliases,
        "required": bool(field.is_required()),
        "default": default,
        "secret_or_repr_hidden": secret,
        "description": field.description,
        "constraints": [repr(x) for x in field.metadata],
    }

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--source",required=True)
    ap.add_argument("--commit",required=True)
    ap.add_argument("--out",required=True)
    a=ap.parse_args()
    sys.path.insert(0,str(Path(a.source).resolve()))
    from strix.config.settings import (
        ActionApprovalSettings, ContextSettings, DedupeSettings,
        IntegrationSettings, LlmSettings, ModelConnection, RuntimeSettings,
        Settings, TelemetrySettings, ViewerSettings,
    )
    from strix.config import loader
    models=[Settings,LlmSettings,DedupeSettings,ActionApprovalSettings,ContextSettings,
            RuntimeSettings,TelemetrySettings,IntegrationSettings,ViewerSettings,ModelConnection]
    records={}
    for model in models:
        config=dict(getattr(model,"model_config",{}))
        records[model.__name__]={
            "config":{k:(str(v) if not isinstance(v,(str,int,float,bool,type(None),list,dict)) else v) for k,v in config.items()},
            "fields":[field_record(n,f) for n,f in model.model_fields.items()],
        }
    result={
        "repository":"usestrix/strix","commit":a.commit,
        "source":"strix/config/settings.py and strix/config/loader.py",
        "settings_models":records,
        "loader":{
            "default_json_path":str(loader._DEFAULT_PATH),
            "override_variable":"module-level _override set by apply_config_override(path)",
            "precedence":["process environment variables","JSON config env block","Pydantic field defaults"],
            "json_shape":{"env":"mapping of environment variable name to string/value"},
            "memoized":"load_settings caches Settings until apply_config_override invalidates cache",
            "persist":"persist_current merges current env values into active JSON config using secret-file writer (mode 0600)",
            "linked_llm_fields":list(loader._LINKED_LLM_FIELDS),
            "stale_connection_policy":"when model/api_key/api_base changes, saved linked connection fields plus effort models and model connections are dropped to prevent mixed provider credentials",
            "case_sensitive":False,
            "populate_by_name":True,
            "extra":"ignore",
        },
    }
    out=Path(a.out);out.parent.mkdir(parents=True,exist_ok=True)
    out.write_text(json.dumps(result,indent=2,sort_keys=True)+"\n")
    env_aliases=sorted({alias for model in records.values() for f in model["fields"] for alias in f["aliases"]})
    print(f"models={len(records)} fields={sum(len(m['fields']) for m in records.values())} env_aliases={len(env_aliases)}")
    return 0

if __name__=="__main__":
    raise SystemExit(main())
