components {
  id: "object"
  component: "/main/objects/object.script"
  properties {
    id: "min_speed"
    value: "90.0"
    type: PROPERTY_TYPE_NUMBER
  }
  properties {
    id: "max_speed"
    value: "110.0"
    type: PROPERTY_TYPE_NUMBER
  }
  properties {
    id: "owner_id"
    value: "2.0"
    type: PROPERTY_TYPE_NUMBER
  }
}
components {
  id: "seawheed"
  component: "/main/objects/seawheed.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"one\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/assets/sprites/seaweed/seaweed.atlas\"\n"
  "}\n"
  ""
  position {
    z: 0.4
  }
}
