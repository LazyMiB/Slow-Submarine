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
    value: "120.0"
    type: PROPERTY_TYPE_NUMBER
  }
  properties {
    id: "width"
    value: "32.0"
    type: PROPERTY_TYPE_NUMBER
  }
  properties {
    id: "owner_id"
    value: "3.0"
    type: PROPERTY_TYPE_NUMBER
  }
  properties {
    id: "reverse"
    value: "true"
    type: PROPERTY_TYPE_BOOLEAN
  }
}
components {
  id: "fish"
  component: "/main/objects/fish.particlefx"
  position {
    x: -12.0
  }
  rotation {
    z: 0.70710677
    w: 0.70710677
  }
}
components {
  id: "fish1"
  component: "/main/objects/fish.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"anim\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/assets/sprites/fish.tilesource\"\n"
  "}\n"
  ""
  position {
    z: 0.1
  }
}
