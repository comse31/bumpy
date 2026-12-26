components {
  id: "mesh"
  component: "/main/platforms/spike/platform.mesh"
}
components {
  id: "collision_object"
  component: "/main/platforms/platform.collisionobject"
}
components {
  id: "bend"
  component: "/main/platforms/platform.script"
}
components {
  id: "spike"
  component: "/main/platforms/spike/spike.script"
  properties {
    id: "spike"
    value: "1.0"
    type: PROPERTY_TYPE_NUMBER
  }
}
components {
  id: "slope"
  component: "/main/platforms/sloped/sloped.script"
  properties {
    id: "direction"
    value: "0.0"
    type: PROPERTY_TYPE_NUMBER
  }
}
