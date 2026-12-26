components {
  id: "mesh"
  component: "/main/platforms/burning/platform.mesh"
}
components {
  id: "mesh_f2"
  component: "/main/platforms/burning/platform-f2.mesh"
}
components {
  id: "mesh_f3"
  component: "/main/platforms/burning/platform-f3.mesh"
}
components {
  id: "mesh_f4"
  component: "/main/platforms/burning/platform-f4.mesh"
}
components {
  id: "mesh_f5"
  component: "/main/platforms/burning/platform-f5.mesh"
}
components {
  id: "mesh_default"
  component: "/main/platforms/default/platform.mesh"
}
components {
  id: "collision_object"
  component: "/main/platforms/platform.collisionobject"
}
components {
  id: "bend"
  component: "/main/platforms/platform.script"
  properties {
    id: "burning_frames"
    value: "1.0"
    type: PROPERTY_TYPE_NUMBER
  }
}
components {
  id: "burning"
  component: "/main/platforms/burning/burning.script"
  properties {
    id: "burning"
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
