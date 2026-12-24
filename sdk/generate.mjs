import SwaggerParser from "@apidevtools/swagger-parser";
import {readFileSync, writeFileSync} from "node:fs";
import {chdir} from "node:process";
chdir(import.meta.dirname);
const base="../specification/v0.1/openapi/";
const spec=await SwaggerParser.parse(base+"openapi.yaml");
const defs=JSON.parse(readFileSync(base+"schemas/resources.schema.json")).$defs;
const endpoints={};
for (const [path,item] of Object.entries(spec.paths))
  for(const [method,op] of Object.entries(item))
    if(op.operationId) endpoints[op.operationId]=[method.toUpperCase(),path];

function shape(v,py) {
  if(v.$ref) return v.$ref.split("/").pop();
  if(v.enum) return py?"Literal["+v.enum.map(JSON.stringify).join(", ")+"]":v.enum.map(JSON.stringify).join(" | ");
  if("const" in v)return py?"Literal["+JSON.stringify(v.const)+"]":JSON.stringify(v.const);
  if (Array.isArray(v.type)) return v.type.map(type=>shape({type},py)).join(" | ");
  if(v.type==="array") return py?"list["+shape(v.items??{},py)+"]":"Array<"+shape(v.items??{},py)+">";
  return (py?{string:"str",integer:"int",number:"float",boolean:"bool",null:"None",object:"dict[str, Any]"}:
    {string:"string",integer:"number",number:"number",boolean:"boolean",object:"Record<string, unknown>",null:"null"})[v.type]??(py?"Any":"unknown");
}
for(const py of [true,false]){
  const lines=py?["# Generated from OpenAPI. Run node sdk/generate.mjs.","from __future__ import annotations","from typing import Any, Literal, NotRequired, TypedDict"]:
    ["// Generated from OpenAPI. Run node sdk/generate.mjs."];
  lines.push((py?"VERSION = ":"export const VERSION = ")+JSON.stringify("v"+spec.info.version)+(py?"":";"));
  lines.push((py?"ROUTES = ":"export const ROUTES = ")+JSON.stringify(endpoints,null,2)+(py?"":" as const;"));
  for(const [name,v] of Object.entries(defs)){
    if(name==="Input"){lines.push(py?"Input = TextInput | MediaSource":"export type Input = TextInput | MediaSource;");continue;}
    if(!v.properties){lines.push(py?name+" = "+shape(v,py):"export type "+name+" = "+shape(v,py)+";");continue;}
    lines.push(py?"\nclass "+name+"(TypedDict):":"export interface "+name+" {");
    for(const [key,field] of Object.entries(v.properties)){
      const required=v.required?.includes(key);
      const t=shape(field,py);
      lines.push(py?"    "+key+": "+(required?t:"NotRequired["+t+"]"):"  "+key+(required?"":"?")+": "+t+";");
    }
    if(!py)lines.push("}");
  }
  writeFileSync(py?"python/omgp/_generated.py":"typescript/generated.ts",lines.join("\n")+"\n");
}
