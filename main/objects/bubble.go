components {
  id: "object"
  component: "/main/objects/object.script"
  properties {
    id: "min_speed"
    value: "40.0"
    type: PROPERTY_TYPE_NUMBER
  }
  properties {
    id: "max_speed"
    value: "50.0"
    type: PROPERTY_TYPE_NUMBER
  }
}
embedded_components {
  id: "bubble"
  type: "sprite"
  data: "default_animation: \"anim\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/assets/sprites/bubble.tilesource\"\n"
  "}\n"
  ""
  position {
    z: 0.2
  }
}
