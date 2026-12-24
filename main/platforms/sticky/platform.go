components {
  id: "mesh"
  component: "/main/platforms/sticky/platform.mesh"
}
components {
  id: "collision_object"
  component: "/main/platforms/platform.collisionobject"
}
components {
  id: "sticky"
  component: "/main/platforms/sticky/sticky.script"
  properties {
    id: "sticky"
    value: "1.0"
    type: PROPERTY_TYPE_NUMBER
  }
}
components {
  id: "bend"
  component: "/main/platforms/platform.script"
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
